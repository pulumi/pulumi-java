// Copyright 2022, Pulumi Corporation.  All rights reserved.

//nolint:goconst
package java

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/syntax"
	"golang.org/x/exp/maps"

	"github.com/zclconf/go-cty/cty"

	"github.com/hashicorp/hcl/v2"
	"github.com/pulumi/pulumi/pkg/v3/codegen"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model/format"
	"github.com/pulumi/pulumi/pkg/v3/codegen/pcl"
	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	"github.com/pulumi/pulumi/sdk/v3/go/common/encoding"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/contract"
	"github.com/pulumi/pulumi/sdk/v3/go/common/workspace"

	"github.com/pulumi/pulumi-java/pkg/codegen/java/names"
)

const (
	pulumiToken    = "pulumi"
	providersToken = "providers"
)

type generator struct {
	// The formatter to use when generating code.
	*format.Formatter
	program *pcl.Program
	// TODO
	diagnostics                 hcl.Diagnostics
	currentResourcePropertyType schema.Type
	// keep track of variable identifiers which are the result of an invoke
	// for example "var resourceGroup = GetResourceGroup.invokeAsync(...)"
	// we will keep track of "resourceGroup" -> schema(GetResourceGroup)
	//
	// later on when apply a traversal sush as resourceGroup.getName(),
	// we should rewrite it as resourceGroup.thenApply(getResourceGroupResult -> getResourceGroupResult.getName())
	functionInvokes          map[string]*schema.Function
	emittedTypeImportSymbols codegen.StringSet
	// Nested static config classes synthesized for `object(...)` config
	// variables, emitted after the stack method closes. Order is preserved so
	// generated code is stable.
	objectConfigs []objectConfigClass
	// Object types of inline object literals (`{ ... }`) that are emitted as
	// `java.util.Map`. Attribute access on these must lower to `.get("key")`
	// rather than the `.attr()` getters used for schema and config POJOs.
	objectLiteralTypes       map[*model.ObjectType]bool
	forVariableSubstitutions map[string]string
	numericRangeIndex        string
}

// objectConfigClass captures everything needed to emit a synthesized nested
// static class for a `config "<name>" "object({...})" {}` declaration.
type objectConfigClass struct {
	className string
	objType   *model.ObjectType
}

// genComment generates a comment into the output.
func (g *generator) genComment(w io.Writer, comment syntax.Comment) {
	for _, l := range comment.Lines {
		g.Fgenf(w, "%s//%s\n", g.Indent, l)
	}
}

// genTrivia generates the list of trivia associated with a given token.
func (g *generator) genTrivia(w io.Writer, token syntax.Token) {
	for _, t := range token.LeadingTrivia {
		if c, ok := t.(syntax.Comment); ok {
			g.genComment(w, c)
		}
	}
	for _, t := range token.TrailingTrivia {
		if c, ok := t.(syntax.Comment); ok {
			g.genComment(w, c)
		}
	}
}

func (g *generator) GenTemplateExpression(w io.Writer, expr *model.TemplateExpression) {
	// If the destination resource property is an enum and this template is a single
	// string literal, emit the matching enum member reference instead of the raw string.
	if enumType := enumForType(g.currentResourcePropertyType); enumType != nil && len(expr.Parts) == 1 {
		if lit, ok := expr.Parts[0].(*model.LiteralValueExpression); ok &&
			model.StringType.AssignableFrom(lit.Type()) {
			if ref, ok := enumMemberRef(enumType, lit.Value); ok {
				g.Fgen(w, ref)
				return
			}
		}
	}
	var text, format strings.Builder
	var args []model.Expression
	for _, part := range expr.Parts {
		if lit, ok := part.(*model.LiteralValueExpression); ok && model.StringType.AssignableFrom(lit.Type()) {
			text.WriteString(lit.Value.AsString())
			format.WriteString(strings.ReplaceAll(lit.Value.AsString(), "%", "%%"))
		} else {
			format.WriteString("%s")
			args = append(args, part)
		}
	}

	if len(args) == 0 {
		g.genStringLiteral(w, text.String())
		return
	}

	g.Fgen(w, "String.format(")
	g.genStringLiteral(w, format.String())
	for _, arg := range args {
		g.Fgenf(w, ", %.v", arg)
	}
	g.Fgen(w, ")")
}

func containsFunctionCall(functionName string, nodes []pcl.Node) bool {
	foundRangeCall := false
	for _, node := range nodes {
		diags := node.VisitExpressions(model.IdentityVisitor, func(x model.Expression) (model.Expression, hcl.Diagnostics) {
			// Ignore the node if it is not a call to invoke.
			call, ok := x.(*model.FunctionCallExpression)
			if !ok {
				return x, nil
			}

			if call.Name == functionName {
				foundRangeCall = true
			}

			return x, nil
		})

		contract.Assertf(len(diags) == 0, "unexpected diagnostics: %v", diags)
	}

	return foundRangeCall
}

// inspectFunctionCall visits the provided nodes and calls the inspect function
// for every function call expression it encounters.
func inspectFunctionCall(nodes []pcl.Node, inspect func(*model.FunctionCallExpression)) {
	for _, node := range nodes {
		diags := node.VisitExpressions(model.IdentityVisitor, func(x model.Expression) (model.Expression, hcl.Diagnostics) {
			// Ignore the node if it is not a function call.
			call, ok := x.(*model.FunctionCallExpression)
			if !ok {
				return x, nil
			}

			inspect(call)
			return x, nil
		})

		contract.Assertf(len(diags) == 0, "unexpected diagnostics: %v", diags)
	}
}

func hasIterableResources(nodes []pcl.Node) bool {
	for _, node := range nodes {
		switch node := node.(type) {
		case *pcl.Resource:
			resource := node
			if resource.Options != nil && resource.Options.Range != nil {
				return true
			}
		}
	}

	return false
}

func containsRangeExpr(nodes []pcl.Node) bool {
	return hasIterableResources(nodes) || containsFunctionCall("readDir", nodes)
}

func containsForExpression(nodes []pcl.Node) bool {
	found := false
	for _, node := range nodes {
		diags := node.VisitExpressions(model.IdentityVisitor, func(x model.Expression) (model.Expression, hcl.Diagnostics) {
			if _, ok := x.(*model.ForExpression); ok {
				found = true
			}
			return x, nil
		})
		contract.Assertf(len(diags) == 0, "unexpected diagnostics: %v", diags)
	}
	return found
}

func containsSplatExpression(nodes []pcl.Node) bool {
	found := false
	for _, node := range nodes {
		diags := node.VisitExpressions(model.IdentityVisitor, func(x model.Expression) (model.Expression, hcl.Diagnostics) {
			if _, ok := x.(*model.SplatExpression); ok {
				found = true
			}
			return x, nil
		})
		contract.Assertf(len(diags) == 0, "unexpected diagnostics: %v", diags)
	}
	return found
}

// containsStringLengthCall reports whether the program calls PCL's length() on a string.
// We emit Strings.length(...) (a grapheme-cluster counter) for these to match length()
// semantics in other Pulumi languages.
func containsStringLengthCall(nodes []pcl.Node) bool {
	found := false
	inspectFunctionCall(nodes, func(call *model.FunctionCallExpression) {
		if call.Name == lengthBuiltin && len(call.Args) == 1 {
			if model.StringType.AssignableFrom(model.ResolveOutputs(call.Args[0].Type())) {
				found = true
			}
		}
	})
	return found
}

// collectObjectLiteralTypes gathers the object types of inline object literals
// (`{ ... }`) that programgen emits as `java.util.Map`. These are the literals
// generated without a schema object-type context, identifiable by their lack of
// schema annotations; schema-typed literals are emitted as typed builders.
func collectObjectLiteralTypes(nodes []pcl.Node) map[*model.ObjectType]bool {
	result := map[*model.ObjectType]bool{}
	for _, node := range nodes {
		diags := node.VisitExpressions(model.IdentityVisitor, func(x model.Expression) (model.Expression, hcl.Diagnostics) {
			if obj, ok := x.(*model.ObjectConsExpression); ok {
				if objType, ok := obj.Type().(*model.ObjectType); ok && len(objType.Annotations) == 0 {
					result[objType] = true
				}
			}
			if call, ok := x.(*model.FunctionCallExpression); ok && call.Name == entriesBuiltin && len(call.Args) == 1 {
				switch model.ResolveOutputs(call.Args[0].Type()).(type) {
				case *model.ListType, *model.TupleType:
				default:
					if list, ok := model.ResolveOutputs(call.Type()).(*model.ListType); ok {
						if elem, ok := list.ElementType.(*model.ObjectType); ok {
							result[elem] = true
						}
					}
				}
			}
			return x, nil
		})
		contract.Assertf(len(diags) == 0, "unexpected diagnostics: %v", diags)
	}
	return result
}

func GenerateProgram(program *pcl.Program) (map[string][]byte, hcl.Diagnostics, error) {
	pcl.MapProvidersAsResources(program)
	// Linearize the nodes into an order appropriate for procedural code generation.
	nodes := pcl.Linearize(program)

	// Import Java-specific schema info.
	// FIX ME: not sure what this is doing...
	packages, err := program.PackageSnapshots()
	if err != nil {
		return nil, nil, err
	}
	for _, p := range packages {
		if err := p.ImportLanguages(map[string]schema.Language{"java": Importer}); err != nil {
			return nil, nil, err
		}
	}

	g := &generator{
		program:                  program,
		functionInvokes:          map[string]*schema.Function{},
		emittedTypeImportSymbols: codegen.NewStringSet(),
		objectLiteralTypes:       collectObjectLiteralTypes(nodes),
	}

	g.Formatter = format.NewFormatter(g)

	var index bytes.Buffer
	g.genPreamble(&index, nodes)

	g.Indented(func() {
		g.Indented(func() {
			for _, n := range nodes {
				g.genNode(&index, n)
			}
		})
	})

	g.genPostamble(&index, nodes)

	files := map[string][]byte{
		"MyStack.java": index.Bytes(),
	}
	return files, g.diagnostics, nil
}

func GenerateProject(
	directory string,
	project workspace.Project,
	program *pcl.Program,
	localDependencies map[string]string,
) error {
	files, diagnostics, err := GenerateProgram(program)
	if err != nil {
		return err
	}
	if diagnostics.HasErrors() {
		return diagnostics
	}

	rootDirectory := directory
	if project.Main != "" {
		directory = filepath.Join(rootDirectory, project.Main)
		// mkdir -p the subdirectory
		err = os.MkdirAll(directory, 0o700)
		if err != nil {
			return fmt.Errorf("create main directory: %w", err)
		}
	}

	// Set the runtime to "java" then marshal to Pulumi.yaml
	project.Runtime = workspace.NewProjectRuntimeInfo("java", nil)
	projectBytes, err := encoding.YAML.Marshal(project)
	if err != nil {
		return err
	}

	filesWithPackages := make(map[string][]byte)

	filesWithPackages[filepath.Join(rootDirectory, "Pulumi.yaml")] = projectBytes

	for fileName, fileContents := range files {
		if fileName == "MyStack.java" {
			fileName = "App.java"
		}
		fileWithPackage := filepath.Join(directory, "src", "main", "java", "generated_program", fileName)
		filesWithPackages[fileWithPackage] = fileContents
	}

	var mavenDependenciesXML bytes.Buffer
	packages, err := program.PackageSnapshots()
	if err != nil {
		return err
	}
	for _, p := range packages {
		packageName := p.Name
		version := p.Version

		// Skip the pulumi package itself, as that is already included by default
		// and listing it twice leads to build errors.
		if packageName == "pulumi" {
			continue
		}

		if version != nil {
			namespace := "pulumi"
			if p.Namespace != "" {
				namespace = sanitizeImport(p.Namespace)
			}
			dependencySection := fmt.Sprintf(
				`<dependency>
					<groupId>com.%s</groupId>
					<artifactId>%s</artifactId>
					<version>%s</version>
				</dependency>`,
				namespace, packageName, version.String(),
			)
			mavenDependenciesXML.WriteString(dependencySection)
		}
	}

	repositories := make(map[string]bool)

	// If no version is specified for the pulumi package, use the default SDK version. In either case, presently we emit
	// a "soft" dependency requirement, which essentially means that it will be used if no other preference is expressed
	// in the dependency tree. See https://maven.apache.org/pom.html#Dependency_Version_Requirement_Specification for
	// more information.
	coreSDKVersion := DefaultSdkVersion.String()
	for name, dep := range localDependencies {
		parts := strings.Split(dep, ":")
		if len(parts) < 3 {
			return fmt.Errorf(
				"invalid dependency for %s %s; must be of the form groupId:artifactId:version[:repositoryPath]",
				name, dep,
			)
		}

		if name == "pulumi" {
			coreSDKVersion = parts[2]
		}

		if len(parts) == 4 {
			repositories[parts[3]] = true
		}
	}

	repositoryURLs := maps.Keys(repositories)
	slices.Sort(repositoryURLs)

	var repositoriesXML bytes.Buffer
	if len(repositoryURLs) > 0 {
		repositoriesXML.WriteString(`
			<repositories>`)

		for id, url := range repositoryURLs {
			repositoriesXML.WriteString(fmt.Sprintf(`
				<repository>
					<id>repository-%d</id>
					<url>file://%s</url>
				</repository>`, id, url))
		}

		repositoriesXML.WriteString(`
			</repositories>
`)
	}

	mavenPomXML := bytes.NewBufferString(fmt.Sprintf(
		`<?xml version="1.0" encoding="UTF-8"?>
		<project xmlns="http://maven.apache.org/POM/4.0.0"
				 xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				 xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd">
			<modelVersion>4.0.0</modelVersion>

			<groupId>com.pulumi</groupId>
			<artifactId>%s</artifactId>
			<version>1.0-SNAPSHOT</version>

			<properties>
				<encoding>UTF-8</encoding>
				<maven.compiler.source>11</maven.compiler.source>
				<maven.compiler.target>11</maven.compiler.target>
				<maven.compiler.release>11</maven.compiler.release>
				<mainClass>generated_program.App</mainClass>
				<mainArgs/>
			</properties>
			%s
			<dependencies>
				<dependency>
					<groupId>com.pulumi</groupId>
					<artifactId>pulumi</artifactId>
					<version>%s</version>
				</dependency>
				%s
			</dependencies>

			<build>
				<plugins>
					<plugin>
						<groupId>org.apache.maven.plugins</groupId>
						<artifactId>maven-jar-plugin</artifactId>
						<version>3.2.2</version>
						<configuration>
							<archive>
								<manifest>
									<addClasspath>true</addClasspath>
									<mainClass>${mainClass}</mainClass>
								</manifest>
							</archive>
						</configuration>
					</plugin>
					<plugin>
						<groupId>org.apache.maven.plugins</groupId>
						<artifactId>maven-assembly-plugin</artifactId>
						<version>3.4.2</version>
						<configuration>
							<archive>
								<manifest>
									<addClasspath>true</addClasspath>
									<mainClass>${mainClass}</mainClass>
								</manifest>
							</archive>
							<descriptorRefs>
								<descriptorRef>jar-with-dependencies</descriptorRef>
							</descriptorRefs>
						</configuration>
						<executions>
							<execution>
								<id>make-my-jar-with-dependencies</id>
								<phase>package</phase>
								<goals>
									<goal>single</goal>
								</goals>
							</execution>
						</executions>
					</plugin>
					<plugin>
						<groupId>org.codehaus.mojo</groupId>
						<artifactId>exec-maven-plugin</artifactId>
						<version>3.1.0</version>
						<configuration>
							<mainClass>${mainClass}</mainClass>
							<commandlineArgs>${mainArgs}</commandlineArgs>
						</configuration>
					</plugin>
					<plugin>
						<groupId>org.apache.maven.plugins</groupId>
						<artifactId>maven-wrapper-plugin</artifactId>
						<version>3.1.1</version>
						<configuration>
							<mavenVersion>3.8.5</mavenVersion>
						</configuration>
					</plugin>
				</plugins>
			</build>
		</project>`,
		project.Name.String(),
		repositoriesXML.String(),
		coreSDKVersion,
		mavenDependenciesXML.String(),
	))
	filesWithPackages[filepath.Join(directory, "pom.xml")] = mavenPomXML.Bytes()

	for filePath, data := range filesWithPackages {
		dir := filepath.Dir(filePath)
		err := os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			return fmt.Errorf("could not create output directory %s: %w", dir, err)
		}
		err = os.WriteFile(filePath, data, 0o600)
		if err != nil {
			return fmt.Errorf("could not write output program: %w", err)
		}
	}

	return nil
}

func (g *generator) genImport(w io.Writer, qualifiedName string) {
	g.Fprintf(w, "import %s;\n", qualifiedName)
}

func (g *generator) genIndent(w io.Writer) {
	g.Fgenf(w, "%s", g.Indent)
}

func (g *generator) genNewline(w io.Writer) {
	g.Fgen(w, "\n")
}

// Checks whether any of the input nodes is a configuration variable
func containConfigVariables(nodes []pcl.Node) bool {
	for _, node := range nodes {
		switch node.(type) {
		case *pcl.ConfigVariable:
			return true
		}
	}

	return false
}

func cleanModule(module string) string {
	if strings.Contains(module, "/") {
		// if it is a function module
		// e.g. index/getAvailabilityZones
		moduleParts := strings.Split(module, "/")
		// unless it is just a version e.g. core/v1
		// then return it as is
		if len(moduleParts) == 2 && strings.HasPrefix(moduleParts[1], "v") {
			return module
		}
		return moduleParts[0]
	}

	return module
}

// Decides when to ignore a module in import definition
func ignoreModule(module string) bool {
	return module == "" || module == "index"
}

// Removes dashes and replaces slash with underscore
func sanitizeImport(name string) string {
	// TODO to be revised when https://github.com/pulumi/pulumi-java/issues/381 is resolved
	// e.g. azure-native becomes azurenative
	withoutDash := strings.ReplaceAll(name, "-", "")
	// e.g. kubernetes.core/v1 becomes kubernetes.core_v1
	replacedSlash := strings.ReplaceAll(withoutDash, "/", "_")
	// Escape per-segment identifiers (e.g. a package named "enum" becomes "enum_")
	// so the resulting dotted import matches the SDK's generated package layout.
	parts := strings.Split(replacedSlash, ".")
	for i, p := range parts {
		parts[i] = names.Ident(p).String()
	}
	return strings.Join(parts, ".")
}

// Checks if this is a builtin resource type (StackReference, Stash) that lives in com.pulumi.resources.
func isBuiltin(pkg, module, member string) bool {
	if pkg != "pulumi" {
		return false
	}
	if member == "StackReference" || member == "StackReferenceArgs" {
		return true
	}
	if module == "index" && (member == "Stash" || member == "StashArgs") {
		return true
	}
	return false
}

// extensionPackageName remaps a token's package segment to the owning package's
// name for an extension parameterization.
func extensionPackageName(pkg string, ref schema.PackageReference) string {
	if ref == nil {
		return pkg
	}
	def, err := ref.Definition()
	if err != nil || def.ExtensionParameterization == nil {
		return pkg
	}
	if pkg == def.ExtensionParameterization.BaseProvider.Name {
		return def.Name
	}
	return pkg
}

func pulumiImport(pkg string, module string, member string, namespace string) string {
	if namespace == "" {
		namespace = "pulumi"
	}
	module = cleanModule(module)
	if isBuiltin(pkg, module, member) {
		return "com.pulumi.resources." + member
	}
	if ignoreModule(module) {
		return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg) + "." + member
	} else if module == "" {
		return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg)
	}
	return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg) + "." + sanitizeImport(module) + "." + member
}

// For resource imports we need to consider the package reference in the schema of the resource
// for generating the import, as it can override the default 'com.pulumi' base package.
func pulumiResourceImport(r *pcl.Resource, pkg string, module string, member string) string {
	module = cleanModule(module)
	if isBuiltin(pkg, module, member) {
		return "com.pulumi.resources." + member
	}
	importName := "com.pulumi."
	if r.Schema != nil && r.Schema.PackageReference != nil {
		pkg = extensionPackageName(pkg, r.Schema.PackageReference)
		module = r.Schema.PackageReference.TokenToModule(r.Schema.Token)
		def, err := r.Schema.PackageReference.Definition()
		contract.AssertNoErrorf(err, "failed to get package definition for %s", r.Schema.Token)
		if info, ok := def.Language["java"].(PackageInfo); ok {
			importName = info.BasePackageOrDefault()
		} else if r.Schema.PackageReference.Namespace() != "" {
			importName = "com." + sanitizeImport(r.Schema.PackageReference.Namespace()) + "."
		}
	}

	if ignoreModule(module) {
		return importName + sanitizeImport(pkg) + "." + member
	} else if module == "" {
		return importName + sanitizeImport(pkg)
	}
	return importName + sanitizeImport(pkg) + "." + sanitizeImport(module) + "." + member
}

func pulumiInputImport(pkg string, module string, member string, namespace string) string {
	if namespace == "" {
		namespace = "pulumi"
	}
	module = cleanModule(module)
	if ignoreModule(module) {
		return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg) + ".inputs." + member
	}
	return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg) + "." +
		sanitizeImport(module) + ".inputs." + member
}

func literalExprText(expr model.Expression) (string, bool) {
	if lit, ok := expr.(*model.LiteralValueExpression); ok {
		if lit.Value.IsNull() {
			return "", false
		}
		return lit.Value.AsString(), true
	}

	if templateExpr, ok := expr.(*model.TemplateExpression); ok {
		if len(templateExpr.Parts) == 1 {
			return literalExprText(templateExpr.Parts[0])
		}
	}

	return "", false
}

// collectExprImports walks expr against its schema type, descending through Array, Map,
// Union, and Input wrappers, and returns the Java imports for every nested object
// instantiation it finds.
func collectExprImports(expr model.Expression, schemaType schema.Type, namespace string) []string {
	switch t := codegen.UnwrapType(schemaType).(type) {
	case *schema.ObjectType:
		object, ok := expr.(*model.ObjectConsExpression)
		if !ok {
			return nil
		}
		return collectObjectImports(object, t, namespace)
	case *schema.ArrayType:
		tuple, ok := expr.(*model.TupleConsExpression)
		if !ok {
			return nil
		}
		imports := make([]string, 0)
		for _, element := range tuple.Expressions {
			imports = append(imports, collectExprImports(element, t.ElementType, namespace)...)
		}
		return imports
	case *schema.MapType:
		object, ok := expr.(*model.ObjectConsExpression)
		if !ok {
			return nil
		}
		imports := make([]string, 0)
		for _, item := range object.Items {
			imports = append(imports, collectExprImports(item.Value, t.ElementType, namespace)...)
		}
		return imports
	case *schema.UnionType:
		imports := make([]string, 0)
		for _, element := range t.ElementTypes {
			imports = append(imports, collectExprImports(expr, element, namespace)...)
		}
		return imports
	}
	return nil
}

// Recursively derives imports from object by using its property type and
// any nested object property that it instantiates
func collectObjectImports(
	object *model.ObjectConsExpression, objectType *schema.ObjectType, namespace string,
) []string {
	imports := make([]string, 0)
	// add imports of the type itself
	fullyQualifiedTypeName := objectType.Token
	nameParts := strings.Split(fullyQualifiedTypeName, ":")
	objectTypeName := names.Title(nameParts[len(nameParts)-1])
	pkg, module := nameParts[0], nameParts[1]
	pkg = extensionPackageName(pkg, objectType.PackageReference)

	if objectType.IsInputShape() {
		if !strings.HasSuffix(objectTypeName, "Args") {
			objectTypeName = objectTypeName + "Args"
		}

		imports = append(imports, pulumiInputImport(pkg, module, objectTypeName, namespace))
	} else {
		imports = append(imports, pulumiImport(pkg, module, objectTypeName, namespace))
	}

	// then recurse into each property using its declared schema type. This walks
	// through nested objects as well as arrays, maps, and unions of objects.
	for _, property := range object.Items {
		innerObjectKey, ok := literalExprText(property.Key)
		if !ok {
			continue
		}
		objectProperty, found := objectType.Property(innerObjectKey)
		if !found {
			continue
		}
		imports = append(imports, collectExprImports(property.Value, objectProperty.Type, namespace)...)
	}

	return imports
}

func (g *generator) collectResourceImports(resource *pcl.Resource) []string {
	imports := make([]string, 0)
	pkg, module, name, _ := pcl.DecomposeToken(resource.GetToken())
	resourceImport := pulumiResourceImport(resource, pkg, module, names.Title(name))
	imports = append(imports, resourceImport)
	if len(resource.Inputs) > 0 || hasCustomResourceOptions(resource) {
		// import args type name
		argsTypeName := g.resourceArgsTypeName(resource)
		alreadyFullyQualified := strings.Contains(argsTypeName, ".")
		if !alreadyFullyQualified {
			resourceArgsImport := pulumiResourceImport(resource, pkg, module, argsTypeName)
			imports = append(imports, resourceArgsImport)
		} else {
			imports = append(imports, argsTypeName)
		}
		resourceProperties := typedResourceProperties(resource)
		namespace := ""
		if resource.Schema != nil && resource.Schema.PackageReference != nil {
			namespace = resource.Schema.PackageReference.Namespace()
		}
		for _, inputProperty := range resource.Inputs {
			imports = append(imports, collectExprImports(
				inputProperty.Value, resourceProperties[inputProperty.Name], namespace)...)
		}
	}

	return imports
}

func (g *generator) functionImportDef(tokenArg model.Expression) (string, string) {
	token, ok := literalExprText(tokenArg)
	if !ok {
		return "", ""
	}
	tokenRange := tokenArg.SyntaxNode().Range()

	// Compute the resource type from the Pulumi type token.
	pkg, module, member, _ := pcl.DecomposeToken(token, tokenRange)
	if fn, found := g.findFunctionSchema(tokenArg); found {
		pkg = extensionPackageName(pkg, fn.PackageReference)
	}
	pkg = sanitizeImport(pkg)
	module = sanitizeImport(module)
	member = sanitizeImport(member)
	if ignoreModule(module) {
		importDef := "com.pulumi." + pkg + "." + names.Title(pkg) + "Functions"
		return importDef, member
	}

	return pulumiImport(pkg, module, names.Title(module)+"Functions", ""), member
}

func (g *generator) collectFunctionCallImports(functionCall *model.FunctionCallExpression) []string {
	imports := make([]string, 0)
	switch functionCall.Name {
	case pcl.Invoke:
		fullyQualifiedFunctionImport, funcName := g.functionImportDef(functionCall.Args[0])
		imports = append(imports, fullyQualifiedFunctionImport)
		functionSchema, foundFunction := g.findFunctionSchema(functionCall.Args[0])
		if foundFunction {
			invokeArgumentsExpr := functionCall.Args[1]
			switch invokeArgumentsExpr := invokeArgumentsExpr.(type) {
			case *model.ObjectConsExpression:
				argumentsExpr := invokeArgumentsExpr
				if functionSchema.Inputs == nil {
					g.warnf(functionCall.Args[1].SyntaxNode().Range().Ptr(),
						"cannot determine invoke argument type: the schema for %q has no inputs",
						funcName)
					return imports
				}
				argumentExprType := functionSchema.Inputs.InputShape
				imports = append(imports, collectObjectImports(argumentsExpr, argumentExprType, "")...)
			}
		}
	case "stack", "project", "organization", "rootDirectory":
		// stack(), project(), organization(), and rootDirectory() functions are pulumi built-ins
		// they require the Deployment class
		imports = append(imports, "com.pulumi.deployment.Deployment")
	}

	return imports
}

// Removes duplicate strings. Useful when collecting a distinct set of imports
func removeDuplicates(inputs []string) []string {
	distinctInputs := make([]string, 0)
	seenTexts := make(map[string]bool)
	for _, input := range inputs {
		if _, seen := seenTexts[input]; !seen {
			seenTexts[input] = true
			distinctInputs = append(distinctInputs, input)
		}
	}

	return distinctInputs
}

// Collects fully qualified imports from resource or variable definitions.
// It recursively searches for imports from nested object definitions used in resource
// configuration or used in function calls
func (g *generator) collectImports(nodes []pcl.Node) []string {
	imports := make([]string, 0)

	visitFunctionCalls := func(expr model.Expression) (model.Expression, hcl.Diagnostics) {
		switch expr := expr.(type) {
		case *model.FunctionCallExpression:
			imports = append(imports, g.collectFunctionCallImports(expr)...)
		}
		return expr, nil
	}

	for _, node := range nodes {
		switch node := node.(type) {
		case *pcl.Resource:
			// collect resource imports
			resource := node
			imports = append(imports, g.collectResourceImports(resource)...)
			for _, prop := range resource.Inputs {
				_, diags := model.VisitExpression(prop.Value, model.IdentityVisitor, visitFunctionCalls)
				g.diagnostics = append(g.diagnostics, diags...)
			}
		case *pcl.LocalVariable:
			localVariable := node
			_, diags := model.VisitExpression(localVariable.Definition.Value, model.IdentityVisitor, visitFunctionCalls)
			g.diagnostics = append(g.diagnostics, diags...)
		case *pcl.OutputVariable:
			outputVariable := node
			_, diags := model.VisitExpression(outputVariable.Value, model.IdentityVisitor, visitFunctionCalls)
			g.diagnostics = append(g.diagnostics, diags...)
		case *pcl.PulumiBlock:
			if node.RequiredVersion != nil {
				imports = append(imports, "com.pulumi.deployment.Deployment")
			}
		}
	}

	return removeDuplicates(imports)
}

// checks whether the input expression is an object that has a property "dependsOn"
func containsDependsOnInvokeOption(expr model.Expression) bool {
	if invokeOptions, ok := expr.(*model.ObjectConsExpression); ok {
		for _, item := range invokeOptions.Items {
			if key, ok := literalExprText(item.Key); ok && key == "dependsOn" {
				return true
			}
		}
	}

	return false
}

var preambleImportMembers = codegen.NewStringSet(
	"Context", "Pulumi", "Output", "ArrayList", "Arrays", "Map", "File", "Files", "Paths",
)

// genPreamble generates import statements, main class and stack definition.
func (g *generator) genPreamble(w io.Writer, nodes []pcl.Node) {
	javaStringType := "String"

	g.Fgen(w, "package generated_program;")
	g.genNewline(w)
	g.genNewline(w)
	g.genImport(w, "com.pulumi.Context")
	g.genImport(w, "com.pulumi.Pulumi")
	g.genImport(w, "com.pulumi.core.Output")

	imports := g.collectImports(nodes)

	importMember := func(importDef string) string {
		return importDef[strings.LastIndex(importDef, ".")+1:]
	}

	// a map to keep track of member names of imports
	// e.g. ResourceType -> [
	//     com.pulumi.my_package.ResourceType
	//     com.pulumi.your_package.ResourceType
	// ]
	importsByMember := map[string]codegen.StringSet{}
	for _, importDef := range imports {
		importMember := importMember(importDef)
		if _, ok := importsByMember[importMember]; !ok {
			// initialize the set
			importsByMember[importMember] = codegen.NewStringSet()
		}

		importsByMember[importMember].Add(importDef)
	}

	// if we have two imports such as the following:
	// - com.pulumi.my_package.ResourceType
	// - com.pulumi.your_package.ResourceType
	// then we shouldn't generate import statements for them
	// instead, we use the fully qualified name at the usage site
	importsWithDuplicateName := codegen.NewStringSet()
	emittedTypeImportSymbols := codegen.NewStringSet()
	for _, importDef := range imports {
		if len(importsByMember[importMember(importDef)]) > 1 || preambleImportMembers.Has(importMember(importDef)) {
			importsWithDuplicateName.Add(importDef)
		} else {
			emittedTypeImportSymbols.Add(importDef)
		}
	}

	// Write out the specific imports from used nodes
	for _, importDef := range imports {
		if strings.HasSuffix(importDef, ".String") {
			// A type named `String` is being imported so we need to fully qualify our
			// use of the built-in `java.lang.String` type to avoid the conflict.
			javaStringType = "java.lang.String"
		}

		if emittedTypeImportSymbols.Has(importDef) {
			// do not generate import statements for symbols with duplicate members
			// because those will require full qualification at the usage site
			g.genImport(w, importDef)
		}
	}

	g.emittedTypeImportSymbols = emittedTypeImportSymbols

	functionImports := codegen.NewStringSet()

	inspectFunctionCall(nodes, func(call *model.FunctionCallExpression) {
		switch call.Name {
		case "toJSON":
			functionImports.Add("static com.pulumi.codegen.internal.Serialization.*")
		case "readDir":
			functionImports.Add("static com.pulumi.codegen.internal.Files.readDir")
		case "readFile":
			functionImports.Add("static com.pulumi.codegen.internal.Files.readFile")
		case "filebase64":
			functionImports.Add("static com.pulumi.codegen.internal.Files.fileBase64")
		case "filebase64sha256":
			functionImports.Add("static com.pulumi.codegen.internal.Files.fileBase64Sha256")
		case "sha1":
			functionImports.Add("static com.pulumi.codegen.internal.Strings.computeSHA1")
		case "singleOrNone":
			functionImports.Add("static com.pulumi.codegen.internal.Lists.singleOrNone")
		case entriesBuiltin:
			switch model.ResolveOutputs(call.Args[0].Type()).(type) {
			case *model.ListType, *model.TupleType:
			default:
				functionImports.Add("static com.pulumi.codegen.internal.Maps.entries")
				if isSchemaObject(call.Args[0]) {
					functionImports.Add("static com.pulumi.codegen.internal.Maps.toMap")
				}
			}
		case "lookup":
			functionImports.Add("static com.pulumi.codegen.internal.Maps.lookup")
			if isSchemaObject(call.Args[0]) {
				functionImports.Add("static com.pulumi.codegen.internal.Maps.toMap")
			}
		case lengthBuiltin:
			if isSchemaObject(call.Args[0]) {
				functionImports.Add("static com.pulumi.codegen.internal.Maps.toMap")
			}
		case "fileAsset":
			functionImports.Add("com.pulumi.asset.FileAsset")
		case "fileArchive":
			functionImports.Add("com.pulumi.asset.FileArchive")
		case "stringAsset":
			functionImports.Add("com.pulumi.asset.StringAsset")
		case "remoteAsset":
			functionImports.Add("com.pulumi.asset.RemoteAsset")
		case "assetArchive":
			functionImports.Add("com.pulumi.asset.AssetArchive")
		case "remoteArchive":
			functionImports.Add("com.pulumi.asset.RemoteArchive")
		case pcl.Invoke:
			hasInvokeOptions := len(call.Args) == 3
			if hasInvokeOptions {
				if containsDependsOnInvokeOption(call.Args[2]) {
					// for invoke output options, instantiate the builder from its parent class
					// i.e. (new InvokeOutputOptions.Builder()).dependsOn(resource).build()
					functionImports.Add("com.pulumi.deployment.InvokeOutputOptions")
				} else {
					functionImports.Add("com.pulumi.deployment.InvokeOptions")
				}
			}
		}
	})

	for _, functionImport := range functionImports.SortedValues() {
		g.genImport(w, functionImport)
	}

	if containsRangeExpr(nodes) {
		// import the KeyedValue<T> class
		g.genImport(w, "com.pulumi.codegen.internal.KeyedValue")
	}

	if containsStringLengthCall(nodes) {
		g.genImport(w, "com.pulumi.codegen.internal.Strings")
	}

	if containsFunctionCall("range", nodes) || containsForExpression(nodes) {
		g.genImport(w, "java.util.stream.Collectors")
		g.genImport(w, "java.util.stream.IntStream")
	} else if containsSplatExpression(nodes) {
		g.genImport(w, "java.util.stream.Collectors")
	}

	if containsFunctionCall("toBase64", nodes) ||
		containsFunctionCall("fromBase64", nodes) ||
		containsFunctionCall("base64encode", nodes) ||
		containsFunctionCall("base64decode", nodes) {
		g.genImport(w, "java.util.Base64")
	}

	if containsFunctionCall("toBase64", nodes) ||
		containsFunctionCall("fromBase64", nodes) ||
		containsFunctionCall("base64encode", nodes) ||
		containsFunctionCall("base64decode", nodes) ||
		containsFunctionCall("file", nodes) {
		g.genImport(w, "java.nio.charset.StandardCharsets")
	}

	g.genResourceOptionsImports(w, nodes)

	g.genImport(w, "java.util.ArrayList")
	g.genImport(w, "java.util.Arrays")
	g.genImport(w, "java.util.Map")
	g.genImport(w, "java.io.File")
	g.genImport(w, "java.nio.file.Files")
	g.genImport(w, "java.nio.file.Paths")

	g.genNewline(w)
	// Emit Stack class signature
	g.Fprint(w, "public class App {")
	g.genNewline(w)
	g.Fprintf(w, "    public static void main(%s[] args) {\n", javaStringType)
	g.Fgen(w, "        Pulumi.run(App::stack);\n")
	g.Fgen(w, "    }\n")
	g.genNewline(w)
	g.Fprint(w, "    public static void stack(Context ctx) {\n")
	if containConfigVariables(nodes) {
		g.Fprint(w, "        final var config = ctx.config();\n")
	}
}

// genPostamble closes the method and the class and declares stack output statements.
func (g *generator) genPostamble(w io.Writer, _ []pcl.Node) {
	g.Indented(func() {
		g.genIndent(w)
		g.Fgen(w, "}\n")
	})
	g.genObjectConfigClasses(w)
	g.Fprint(w, "}\n")
}

// genObjectConfigClasses emits a nested static class for each `object(...)`
// config variable encountered. Each property becomes a private field (Gson
// writes it reflectively during deserialization) exposed through a method
// accessor that matches the `.attr()` style the traversal codegen emits.
func (g *generator) genObjectConfigClasses(w io.Writer) {
	for _, c := range g.objectConfigs {
		g.Fprint(w, "\n")
		g.Fprintf(w, "    public static class %s {\n", c.className)
		propNames := make([]string, 0, len(c.objType.Properties))
		for n := range c.objType.Properties {
			propNames = append(propNames, n)
		}
		slices.Sort(propNames)
		for _, propName := range propNames {
			propType := c.objType.Properties[propName]
			javaType := javaPropertyTypeName(model.ResolveOutputs(propType))
			fieldName := names.MakeValidIdentifier(propName)
			g.Fprintf(w, "        private %s %s;\n", javaType, fieldName)
			g.Fprintf(w, "        public %s %s() { return %s; }\n", javaType, fieldName, fieldName)
		}
		g.Fprint(w, "    }\n")
	}
}

// javaPropertyTypeName renders a PCL property type as a Java type expression
// suitable for a config POJO field. Unsupported / dynamic shapes fall back to
// `Object`, which Gson still deserializes losslessly via its generic handling.
func javaPropertyTypeName(t model.Type) string {
	t = unwrapOptional(t)
	switch t := t.(type) {
	case *model.ListType:
		return "java.util.List<" + javaPropertyTypeName(t.ElementType) + ">"
	case *model.MapType:
		return "java.util.Map<String, " + javaPropertyTypeName(t.ElementType) + ">"
	}
	return javaErasedTypeName(t)
}

// javaErasedTypeName returns the raw Java class name for a PCL type, dropping
// any generic parameterization. Suitable for `.class` literals and any other
// context where Java erasure forbids generics.
func javaErasedTypeName(t model.Type) string {
	t = unwrapOptional(t)
	switch t {
	case model.BoolType:
		return "Boolean"
	case model.IntType:
		return "Integer"
	case model.NumberType:
		return "Double"
	case model.StringType:
		return "String"
	}
	switch t.(type) {
	case *model.ListType:
		return "java.util.List"
	case *model.MapType:
		return "java.util.Map"
	}
	return "Object"
}

// resourceTypeName computes the Java resource class name for the given resource.
func (g *generator) resourceTypeName(resource *pcl.Resource) string {
	return g.resourceClassName(resource, "")
}

// resourceArgsTypeName computes the Java arguments class name for the given resource.
func (g *generator) resourceArgsTypeName(r *pcl.Resource) string {
	return g.resourceClassName(r, "Args")
}

func (g *generator) resourceClassName(resource *pcl.Resource, suffix string) string {
	// Compute the resource type from the Pulumi type token.
	pkg, module, member, diags := pcl.DecomposeToken(resource.GetToken())
	contract.Assertf(len(diags) == 0, "failed to decompose resource token: %v", diags)
	if pkg == pulumiToken && module == providersToken {
		member = "Provider"
	}
	member = names.Title(member) + suffix

	if !g.emittedTypeImportSymbols.Has(pulumiResourceImport(resource, pkg, module, member)) {
		// if we didn't emit an import statement for this symbol
		// it means that there was a duplicate member name in the imports
		// so return the fully qualified resource name
		return pulumiResourceImport(resource, pkg, module, member)
	}

	return member
}

// Returns the expression that should be emitted for a resource's "name" parameter given its base name
func makeResourceName(baseName string, suffix string) string {
	if suffix == "" {
		return escapedJavaString(baseName).String()
	}
	return escapedJavaString(baseName+"-").String() + " + " + suffix
}

func (g *generator) findFunctionSchema(token model.Expression) (*schema.Function, bool) {
	tk, validToken := literalExprText(token)
	if !validToken {
		return nil, false
	}

	for _, pkg := range g.program.PackageReferences() {
		fn, ok, err := pcl.LookupFunction(pkg, tk)
		if !ok {
			continue
		}
		if err != nil {
			g.diagnostics = append(g.diagnostics, &hcl.Diagnostic{
				Severity: hcl.DiagWarning,
				Summary:  fmt.Sprintf("Could not find function schema for '%s'", token),
				Detail:   err.Error(),
				Subject:  token.SyntaxNode().Range().Ptr(),
			})
			return nil, false
		}
		return fn, true
	}
	return nil, false
}

func getTraversalKey(traversal hcl.Traversal) string {
	for _, part := range traversal {
		switch part := part.(type) {
		case hcl.TraverseAttr:
			return cty.StringVal(part.Name).AsString()
		case hcl.TraverseIndex:
			return part.Key.AsString()
		default:
			contract.Failf("unexpected traversal part of type %T (%v)", part, part.SourceRange())
		}
	}

	return ""
}

// Returns whether a resource has a custom resource option (other than range)
func hasCustomResourceOptions(resource *pcl.Resource) bool {
	if resource.Options == nil {
		return false
	}

	return resource.Options.IgnoreChanges != nil ||
		resource.Options.DependsOn != nil ||
		resource.Options.Parent != nil ||
		resource.Options.Protect != nil ||
		resource.Options.DeleteBeforeReplace != nil ||
		resource.Options.RetainOnDelete != nil ||
		resource.Options.ImportID != nil ||
		resource.Options.Provider != nil ||
		resource.Options.HideDiffs != nil ||
		resource.Options.ReplaceOnChanges != nil ||
		resource.Options.ReplaceWith != nil ||
		resource.Options.ReplacementTrigger != nil ||
		resource.Options.DeletedWith != nil ||
		resource.Options.Aliases != nil ||
		resource.Options.AdditionalSecretOutputs != nil ||
		resource.Options.CustomTimeouts != nil ||
		resource.Options.Version != nil ||
		pcl.NeedsPluginDownloadURLResourceOption(resource.Options.PluginDownloadURL, resource.Schema) ||
		(resource.Options.Providers != nil && isComponentResource(resource))
}

func isComponentResource(resource *pcl.Resource) bool {
	return resource.Schema != nil && resource.Schema.IsComponent
}

// genResourceOptionsImports generates imports for the `CustomResourceOptions` and `Alias` classes.
func (g *generator) genResourceOptionsImports(w io.Writer, programNodes []pcl.Node) {
	customResourceOptions := false
	componentResourceOptions := false
	hasAliases := false
	hasCustomTimeouts := false

	for _, node := range programNodes {
		switch node := node.(type) {
		case *pcl.Resource:
			resource := node
			if hasCustomResourceOptions(resource) {
				if isComponentResource(resource) {
					componentResourceOptions = true
				} else {
					customResourceOptions = true
				}
				if resource.Options.Aliases != nil {
					hasAliases = true
				}
				if resource.Options.CustomTimeouts != nil {
					hasCustomTimeouts = true
				}
			}
		}
	}

	if customResourceOptions {
		g.genImport(w, "com.pulumi.resources.CustomResourceOptions")
	}
	if componentResourceOptions {
		g.genImport(w, "com.pulumi.resources.ComponentResourceOptions")
	}
	if hasAliases {
		g.genImport(w, "com.pulumi.core.Alias")
	}
	if hasCustomTimeouts {
		g.genImport(w, "com.pulumi.resources.CustomTimeouts")
	}
}

func (g *generator) genCustomResourceOptions(w io.Writer, resource *pcl.Resource) {
	if isComponentResource(resource) {
		g.Fgen(w, "ComponentResourceOptions.builder()")
	} else {
		g.Fgen(w, "CustomResourceOptions.builder()")
	}
	g.Indented(func() {
		genPropertyPath := func(w io.Writer, expr model.Expression) {
			// Resource property paths (ignoreChanges, replaceOnChanges, etc.) are
			// ScopeTraversalExpressions referencing ResourceProperty objects. We need
			// to serialize the traversal as a quoted string path, not as Java code.
			if st, ok := expr.(*model.ScopeTraversalExpression); ok {
				if rp, ok := st.Parts[len(st.Parts)-1].(*pcl.ResourceProperty); ok {
					val, _ := rp.Value(nil)
					g.genStringLiteral(w, val.AsString())
					return
				}
			}
			// Fallback: render the expression directly (e.g. if it's already a string literal).
			g.Fgenf(w, "%v", expr)
		}

		genQuotedList := func(option string, expr model.Expression) {
			g.genIndent(w)
			g.Fgen(w, "."+option+"(")
			switch expr := expr.(type) {
			case *model.TupleConsExpression:
				for index, v := range expr.Expressions {
					genPropertyPath(w, v)
					if index != len(expr.Expressions)-1 {
						g.Fgen(w, ", ")
					}
				}
			default:
				genPropertyPath(w, expr)
			}

			g.Fgen(w, ")")
			g.genNewline(w)
		}

		genVarargsList := func(option string, expr model.Expression) {
			g.genIndent(w)
			saved := g.currentResourcePropertyType
			g.currentResourcePropertyType = &schema.ArrayType{ElementType: schema.AnyType}
			g.Fgenf(w, "."+option+"(%v)", expr)
			g.currentResourcePropertyType = saved
			g.genNewline(w)
		}

		g.genNewline(w)
		if resource.Options.Provider != nil {
			g.genIndent(w)
			g.Fgenf(w, ".provider(%v)", resource.Options.Provider)
			g.genNewline(w)
		}
		if resource.Options.Providers != nil && isComponentResource(resource) {
			if providers, ok := resource.Options.Providers.(*model.ObjectConsExpression); ok {
				g.genIndent(w)
				g.Fgen(w, ".providers(")
				for i, item := range providers.Items {
					if i > 0 {
						g.Fgen(w, ", ")
					}
					g.Fgenf(w, "%v", item.Value)
				}
				g.Fgen(w, ")")
				g.genNewline(w)
			} else {
				genVarargsList("providers", resource.Options.Providers)
			}
		}
		if resource.Options.Protect != nil {
			g.genIndent(w)
			g.Fgenf(w, ".protect(%v)", resource.Options.Protect)
			g.genNewline(w)
		}
		if resource.Options.RetainOnDelete != nil {
			g.genIndent(w)
			g.Fgenf(w, ".retainOnDelete(%v)", resource.Options.RetainOnDelete)
			g.genNewline(w)
		}
		if resource.Options.DeleteBeforeReplace != nil {
			g.genIndent(w)
			g.Fgenf(w, ".deleteBeforeReplace(%v)", resource.Options.DeleteBeforeReplace)
			g.genNewline(w)
		}
		if resource.Options.Parent != nil {
			g.genIndent(w)
			g.Fgenf(w, ".parent(%v)", resource.Options.Parent)
			g.genNewline(w)
		}
		if resource.Options.DependsOn != nil {
			genVarargsList("dependsOn", resource.Options.DependsOn)
		}
		if resource.Options.ReplaceWith != nil {
			genVarargsList("replaceWith", resource.Options.ReplaceWith)
		}
		if resource.Options.ReplacementTrigger != nil {
			g.genIndent(w)
			exprType := model.ResolveOutputs(resource.Options.ReplacementTrigger.Type())
			if _, ok := exprType.(*model.OutputType); ok {
				g.Fgenf(w, ".replacementTrigger(%v)", resource.Options.ReplacementTrigger)
			} else {
				g.Fgenf(w, ".replacementTrigger(Output.of(%v))", resource.Options.ReplacementTrigger)
			}
			g.genNewline(w)
		}
		if resource.Options.DeletedWith != nil {
			g.genIndent(w)
			g.Fgenf(w, ".deletedWith(%v)", resource.Options.DeletedWith)
			g.genNewline(w)
		}
		if resource.Options.IgnoreChanges != nil {
			genQuotedList("ignoreChanges", resource.Options.IgnoreChanges)
		}
		if resource.Options.HideDiffs != nil {
			genQuotedList("hideDiffs", resource.Options.HideDiffs)
		}
		if resource.Options.ReplaceOnChanges != nil {
			genQuotedList("replaceOnChanges", resource.Options.ReplaceOnChanges)
		}
		if resource.Options.AdditionalSecretOutputs != nil {
			genQuotedList("additionalSecretOutputs", resource.Options.AdditionalSecretOutputs)
		}
		if resource.Options.ImportID != nil {
			g.genIndent(w)
			g.Fgenf(w, ".importId(%v)", resource.Options.ImportID)
			g.genNewline(w)
		}
		if resource.Options.Version != nil {
			g.genIndent(w)
			g.Fgenf(w, ".version(%v)", resource.Options.Version)
			g.genNewline(w)
		}
		if pcl.NeedsPluginDownloadURLResourceOption(resource.Options.PluginDownloadURL, resource.Schema) {
			g.genIndent(w)
			g.Fgenf(w, ".pluginDownloadURL(%v)", resource.Options.PluginDownloadURL)
			g.genNewline(w)
		}
		if resource.Options.CustomTimeouts != nil {
			g.genIndent(w)
			g.Fgen(w, ".customTimeouts(CustomTimeouts.builder()")
			g.Indented(func() {
				if obj, ok := resource.Options.CustomTimeouts.(*model.ObjectConsExpression); ok {
					for _, item := range obj.Items {
						key, diags := item.Key.Evaluate(&hcl.EvalContext{})
						contract.Assertf(len(diags) == 0, "Expected no diagnostics, got %d", len(diags))
						g.genNewline(w)
						g.genIndent(w)
						g.Fgenf(w, ".%s(CustomTimeouts.parseTimeoutString(%v))", key.AsString(), item.Value)
					}
				}
			})
			g.genNewline(w)
			g.genIndent(w)
			g.Fgen(w, ".build())")
			g.genNewline(w)
		}
		if resource.Options.Aliases != nil {
			g.genIndent(w)

			g.Fgenf(w, ".aliases(")
			for i, expr := range resource.Options.Aliases.(*model.TupleConsExpression).Expressions {
				if i > 0 {
					g.Fgenf(w, ", ")
				}
				// If the expression is a string literal, we can inline it directly.
				if model.StringType.AssignableFrom(expr.Type()) {
					g.Fgenf(w, "Alias.withUrn(%v)", expr)
					continue
				}
				// Otherwise pull off the fields dynamically.
				obj := expr.(*model.ObjectConsExpression)

				g.Fgenf(w, "Alias.builder()")
				g.Indented(func() {
					for _, item := range obj.Items {
						g.genNewline(w)
						g.genIndent(w)
						// We need a literal key here.
						key, diags := item.Key.Evaluate(&hcl.EvalContext{})
						contract.Assertf(len(diags) == 0, "Expected no diagnostics, got %d", len(diags))

						switch key.AsString() {
						case "name":
							g.Fgenf(w, ".name(%v)", item.Value)
						case "noParent":
							g.Fgenf(w, ".noParent()")
						case "parent":
							g.Fgenf(w, ".parent(%v)", item.Value)
						case "type":
							g.Fgenf(w, ".type(%v)", item.Value)
						}
					}
				})
				g.Fgenf(w, ".build()")
			}
			g.Fgenf(w, ")")
			g.genNewline(w)

		}
		g.genIndent(w)
		g.Fgen(w, ".build()")
	})
}

func typedResourceProperties(resource *pcl.Resource) map[string]schema.Type {
	resourceProperties := map[string]schema.Type{}
	resourceSchema := resource.Schema
	if resourceSchema != nil && resourceSchema.InputProperties != nil {
		for _, property := range resourceSchema.InputProperties {
			if property != nil && property.Type != nil {
				resourceProperties[property.Name] = codegen.UnwrapType(property.Type)
			}
		}
	}

	return resourceProperties
}

// Returns the set of property names that the schema pins to a constant value. Generated args types
// supply these values themselves, and their setters are deprecated, so programs must not set them.
func constPropertyNames(properties []*schema.Property) map[string]bool {
	constProperties := map[string]bool{}
	for _, property := range properties {
		if property.ConstValue != nil {
			constProperties[property.Name] = true
		}
	}

	return constProperties
}

// Object overloads accept Output<Optional<T>> directly; serialization handles both
// wrappers. Use the SDK's type mapping, including union deduplication, to identify them.
func resourceInputIsObject(resource *pcl.Resource, typ schema.Type) bool {
	if typ == nil || resource.Schema == nil || resource.Schema.PackageReference == nil {
		return false
	}
	pkg := resource.Schema.PackageReference
	def, err := pkg.Definition()
	contract.AssertNoErrorf(err, "failed to get package definition for %s", resource.Schema.Token)
	contract.AssertNoErrorf(def.ImportLanguages(map[string]schema.Language{"java": Importer}),
		"failed to import Java package metadata")
	info, _ := def.Language["java"].(PackageInfo)
	mod := &modContext{
		pkg: pkg, packages: info.Packages, basePackageName: info.BasePackageOrDefault(),
	}
	target := mod.typeStringRecHelper(newPseudoClassFileContext(), codegen.UnwrapType(typ),
		inputsQualifier, true, false, true)
	return target.Type.Equal(names.Object)
}

func (g *generator) genResource(w io.Writer, resource *pcl.Resource) {
	resourceTypeName := g.resourceTypeName(resource)
	resourceArgs := g.resourceArgsTypeName(resource)
	variableName := names.LowerCamelCase(names.MakeValidIdentifier(resource.Name()))
	g.genTrivia(w, resource.Definition.Tokens.GetType(""))
	for _, l := range resource.Definition.Tokens.GetLabels(nil) {
		g.genTrivia(w, l)
	}
	g.genTrivia(w, resource.Definition.Tokens.GetOpenBrace())

	if resource.Schema != nil {
		for _, input := range resource.Inputs {
			// We traverse the set of resource input types to make sure that this attribute appears in the schema.
			// However, we'll use the type we've already computed rather than the result of the traversal since the
			// latter will typically be a union of the type we've computed and one or more output types. This may result
			// in inaccurate code generation later on. Arguably this is a bug in the generator, but this will have to do
			// for now.
			targetType, diagnostics := resource.InputType.Traverse(hcl.TraverseAttr{Name: input.Name})
			g.diagnostics = append(g.diagnostics, diagnostics...)
			value := g.lowerExpression(input.Value, targetType.(model.Type))
			input.Value = value
		}
	}

	inputs := make([]*model.Attribute, 0, len(resource.Inputs))
	constProperties := map[string]bool{}
	if resource.Schema != nil {
		constProperties = constPropertyNames(resource.Schema.InputProperties)
	}
	for _, input := range resource.Inputs {
		if !constProperties[input.Name] {
			inputs = append(inputs, input)
		}
	}

	instantiate := func(resName string) {
		resourceProperties := typedResourceProperties(resource)
		if len(inputs) == 0 && !hasCustomResourceOptions(resource) {
			g.Fgenf(w, "new %s(%s)", resourceTypeName, resName)
		} else if len(inputs) == 0 && hasCustomResourceOptions(resource) {
			// generate empty resource args in this case
			emptyArgs := resourceArgs + ".Empty"
			g.Fgenf(w, "new %s(%s, %s, ", resourceTypeName, resName, emptyArgs)
			g.genCustomResourceOptions(w, resource)
			g.Fgen(w, ")")
		} else {
			g.Fgenf(w, "new %s(%s, %s.builder()", resourceTypeName, resName, resourceArgs)
			g.Fgen(w, "\n")
			g.Indented(func() {
				for _, attr := range inputs {
					attributeIdent := names.MakeValidIdentifier(attr.Name)
					attributeSchemaType := resourceProperties[attr.Name]
					g.currentResourcePropertyType = attributeSchemaType
					g.Fgenf(w, "%s.%s(", g.Indent, attributeIdent)
					if resourceInputIsObject(resource, attributeSchemaType) {
						g.Fgenf(w, "%.v", attr.Value)
					} else {
						g.genNullableResourceValue(w, attr.Value)
					}
					g.Fgen(w, ")\n")
				}

				if !hasCustomResourceOptions(resource) {
					g.Fgenf(w, "%s.build())", g.Indent)
				} else {
					g.Fgenf(w, "%s.build(), ", g.Indent)
					g.genCustomResourceOptions(w, resource)
					g.Fgen(w, ")")
				}
			})
		}
	}

	if resource.Options != nil && resource.Options.Range != nil {
		// generate list of resources
		rangeType := model.ResolveOutputs(resource.Options.Range.Type())
		rangeExpr := g.lowerExpression(resource.Options.Range, rangeType)
		isBoolRange := model.InputType(model.BoolType).ConversionFrom(rangeType) == model.SafeConversion
		isNumericRange := model.InputType(model.NumberType).ConversionFrom(rangeExpr.Type()) != model.NoConversion
		if isBoolRange {
			g.Fgenf(w, "%svar %s = %.4o ? ", g.Indent, variableName, rangeExpr)
			instantiate(makeResourceName(resource.LogicalName(), ""))
			g.Fgenf(w, " : null;\n\n")
		} else if isNumericRange {
			// numeric range
			g.Fgenf(w, "%sfinal var %s = new ArrayList<%s>();\n", g.Indent, variableName, resourceTypeName)
			g.Fgenf(w, "%sfor (var i = 0; i < %.12o; i++) {\n", g.Indent, rangeExpr)
			g.Indented(func() {
				// register each resource
				g.Fgenf(w, "%s%s.add(", g.Indent, variableName)
				g.numericRangeIndex = "i"
				instantiate(makeResourceName(resource.LogicalName(), "i"))
				g.numericRangeIndex = ""
				g.Fgenf(w, ");\n\n")
			})
			g.Fgenf(w, "%s\n}\n", g.Indent)

		} else {
			// for each-loop through the elements to creates a resource from each one
			if traversalExpr, ok := resource.Options.Range.(*model.ScopeTraversalExpression); ok {
				if len(traversalExpr.Parts) == 2 {
					// Meaning here we have {root}.{part} expression which the most common
					// check whether {root} is actually a variable name that holds the result
					// of a function invoke
					if functionSchema, isInvoke := g.functionInvokes[traversalExpr.RootName]; isInvoke {
						resultTypeName := names.LowerCamelCase(typeName(functionSchema.Outputs))
						part := getTraversalKey(traversalExpr.Traversal.SimpleSplit().Rel)
						g.genIndent(w)
						g.Fgenf(w, "final var %s = ", resource.Name())
						g.Fgenf(w, "%s.applyValue(%s -> {\n", traversalExpr.RootName, resultTypeName)
						g.Indented(func() {
							g.Fgenf(w, "%sfinal var resources = new ArrayList<%s>();\n", g.Indent, resourceTypeName)
							g.Fgenf(w, "%sfor (var range : KeyedValue.of(%s.%s())) {\n", g.Indent, resultTypeName, part)
							g.Indented(func() {
								suffix := "range.key()"
								g.Fgenf(w, "%svar resource = ", g.Indent)
								instantiate(makeResourceName(resource.LogicalName(), suffix))
								g.Fgenf(w, ";\n\n")
								g.Fgenf(w, "%sresources.add(resource);\n", g.Indent)
							})
							g.Fgenf(w, "%s}\n\n", g.Indent)
							g.Fgenf(w, "%sreturn resources;\n", g.Indent)
						})
						g.Fgenf(w, "%s});\n\n", g.Indent)
						return
					}
				}
			}

			_, isMapRange := rangeType.(*model.MapType)
			isListRange := isListLikeType(rangeType)
			declareCollection := func(collectionName string) {
				if isMapRange {
					g.Fgenf(w, "%sfinal var %s = new java.util.HashMap<String, %s>();\n",
						g.Indent, collectionName, resourceTypeName)
				} else if isListRange {
					g.Fgenf(w, "%sfinal var %s = new ArrayList<%s>();\n", g.Indent, collectionName, resourceTypeName)
				}
			}
			genLoop := func(source, collectionName string) {
				g.Fgenf(w, "%sfor (var range : KeyedValue.of(%s)) {\n", g.Indent, source)
				g.Indented(func() {
					suffix := "range.key()"
					g.Fgenf(w, "%s", g.Indent)
					if isMapRange {
						g.Fgenf(w, "%s.put(range.key(), ", collectionName)
						instantiate(makeResourceName(resource.LogicalName(), suffix))
						g.Fgen(w, ")")
					} else if isListRange {
						g.Fgenf(w, "%s.add(", collectionName)
						instantiate(makeResourceName(resource.LogicalName(), suffix))
						g.Fgen(w, ")")
					} else {
						instantiate(makeResourceName(resource.LogicalName(), suffix))
					}
					g.Fgenf(w, ";\n")
				})
				g.Fgenf(w, "%s}\n", g.Indent)
			}

			_, isOutputRange := resource.Options.Range.Type().(*model.OutputType)
			if isOutputRange && (isMapRange || isListRange) {
				g.Fgenf(w, "%sfinal var %s = %.20v.applyValue(rangeBody -> {\n", g.Indent, variableName, rangeExpr)
				g.Indented(func() {
					declareCollection("resources")
					genLoop("rangeBody", "resources")
					g.Fgenf(w, "%sreturn resources;\n", g.Indent)
				})
				g.Fgenf(w, "%s});\n\n", g.Indent)
			} else {
				declareCollection(variableName)
				var source strings.Builder
				g.Fgenf(&source, "%.12o", rangeExpr)
				genLoop(source.String(), variableName)
				g.Fgen(w, "\n")
			}
		}

	} else {
		// generate single resource
		g.Fgenf(w, "%svar %s = ", g.Indent, variableName)
		suffix := ""
		instantiate(makeResourceName(resource.LogicalName(), suffix))
		g.Fgenf(w, ";\n\n")
	}

	g.genTrivia(w, resource.Definition.Tokens.GetCloseBrace())
}

func (g *generator) genConfigVariable(w io.Writer, configVariable *pcl.ConfigVariable) {
	g.genIndent(w)

	configType := unwrapOptional(model.ResolveOutputs(configVariable.Type()))
	name := names.MakeValidIdentifier(configVariable.Name())
	logicalName := configVariable.LogicalName()
	secret := ""
	if configVariable.Secret {
		secret = "Secret"
	}

	// `get`/`require` accessor suffix per typed config kind. Object/map/dynamic
	// kinds use `getObject`/`requireObject` and need a second argument describing
	// the shape: a `.class` literal for synthesized POJOs, a `TypeShape` builder
	// expression for collections and dynamic values.
	typeSuffix := "Object"
	extraArg := ""
	switch t := configType.(type) {
	case *model.ObjectType:
		className := names.Title(configVariable.Name()) + "Config"
		g.objectConfigs = append(g.objectConfigs, objectConfigClass{className: className, objType: t})
		extraArg = ", " + className + ".class"
	case *model.MapType, *model.ListType:
		extraArg = ", " + javaTypeShapeExpr(t)
	default:
		switch configType {
		case model.BoolType:
			typeSuffix = "Boolean"
		case model.IntType:
			typeSuffix = "Integer"
		case model.NumberType:
			typeSuffix = "Double"
		case model.DynamicType:
			extraArg = ", " + javaTypeShapeExpr(configType)
		default:
			typeSuffix = ""
		}
	}

	if configVariable.DefaultValue != nil && !configVariable.Secret &&
		model.ContainsOutputs(configVariable.DefaultValue.Type()) {
		defaultValue := g.lowerExpression(configVariable.DefaultValue, configVariable.DefaultValue.Type())
		g.Fgenf(w, "final var %s = config.get%s(%s%s).map(Output::of).orElse(%v);",
			name, typeSuffix, escapedJavaString(logicalName), extraArg, defaultValue)
	} else if configVariable.DefaultValue != nil {
		g.Fgenf(w, "final var %s = config.get%s%s(%s%s).orElse(%v);",
			name, secret, typeSuffix, escapedJavaString(logicalName), extraArg, configVariable.DefaultValue)
	} else {
		g.Fgenf(w, "final var %s = config.require%s%s(%s%s);",
			name, secret, typeSuffix, escapedJavaString(logicalName), extraArg)
	}
	g.genNewline(w)
}

// javaTypeShapeExpr returns a Java expression that constructs a TypeShape for
// the given PCL model type. Used for `map(...)` and dynamic configs; inline
// `object(...)` configs use synthesized classes instead.
func javaTypeShapeExpr(t model.Type) string {
	switch t := t.(type) {
	case *model.MapType:
		return fmt.Sprintf("com.pulumi.core.TypeShape.map(String.class, %s)",
			javaTypeClassExpr(t.ElementType))
	case *model.ListType:
		return fmt.Sprintf("com.pulumi.core.TypeShape.list(%s)",
			javaTypeClassExpr(t.ElementType))
	}
	if t == model.DynamicType {
		return "com.pulumi.core.TypeShape.map(String.class, Object.class)"
	}
	return "com.pulumi.core.TypeShape.of(Object.class)"
}

// javaTypeClassExpr returns a `X.class` expression for a PCL model type.
func javaTypeClassExpr(t model.Type) string {
	return javaErasedTypeName(t) + ".class"
}

func (g *generator) isFunctionInvoke(localVariable *pcl.LocalVariable) (*schema.Function, bool) {
	value := localVariable.Definition.Value
	switch value := value.(type) {
	case *model.FunctionCallExpression:
		call := value
		switch call.Name {
		case pcl.Invoke:
			functionSchema, foundFunction := g.findFunctionSchema(call.Args[0])
			if foundFunction {
				return functionSchema, true
			}
		}
	}

	return nil, false
}

func (g *generator) genLocalVariable(w io.Writer, localVariable *pcl.LocalVariable) {
	g.genTrivia(w, localVariable.Definition.Tokens.Name)
	variableName := localVariable.Name()
	declaredName := names.MakeValidIdentifier(variableName)
	functionSchema, isInvokeCall := g.isFunctionInvoke(localVariable)
	g.genIndent(w)
	if isInvokeCall {
		g.functionInvokes[variableName] = functionSchema
		invokeCall := localVariable.Definition.Value.(*model.FunctionCallExpression)
		functionDefinitionWithApplies := g.lowerExpression(invokeCall, invokeCall.Signature.ReturnType)
		g.Fgenf(w, "final var %s = %v;\n", declaredName, functionDefinitionWithApplies)
	} else {
		variable := localVariable.Definition.Value
		g.Fgenf(w, "final var %s = %v;\n", declaredName, g.lowerExpression(variable, variable.Type()))
	}
	g.genNewline(w)
}

func (g *generator) genOutputAssignment(w io.Writer, outputVariable *pcl.OutputVariable) {
	g.genIndent(w)
	targetType := outputVariable.Value.Type()
	if _, ok := targetType.(*model.OutputType); !ok {
		targetType = model.NewOutputType(targetType)
	}
	rewrittenOutVar := g.lowerExpression(outputVariable.Value, targetType)
	g.Fgenf(w, "ctx.export(%s, %v);", escapedJavaString(outputVariable.LogicalName()), rewrittenOutVar)
	g.genNewline(w)
}

func (g *generator) genNode(w io.Writer, n pcl.Node) {
	switch n := n.(type) {
	case *pcl.Resource:
		g.genResource(w, n)
	case *pcl.ConfigVariable:
		g.genConfigVariable(w, n)
	case *pcl.LocalVariable:
		g.genLocalVariable(w, n)
	case *pcl.OutputVariable:
		g.genOutputAssignment(w, n)
	case *pcl.PulumiBlock:
		g.genPulumi(w, n)
	}
}

func (g *generator) genPulumi(w io.Writer, v *pcl.PulumiBlock) {
	if v.RequiredVersion != nil {
		g.Fgenf(w, "%sDeployment.getInstance().requirePulumiVersion(%.v);\n", g.Indent, v.RequiredVersion)
	}
}

// TODO

func (g *generator) genNYI(w io.Writer, reason string, vs ...interface{}) {
	message := fmt.Sprintf("not yet implemented: %s", fmt.Sprintf(reason, vs...))
	g.diagnostics = append(g.diagnostics, &hcl.Diagnostic{
		Severity: hcl.DiagWarning,
		Summary:  message,
		Detail:   message,
	})
	g.Fgenf(w, "\"TODO: %s\"", fmt.Sprintf(reason, vs...))
}

func (g *generator) warnf(location *hcl.Range, reason string, args ...interface{}) {
	g.diagnostics = append(g.diagnostics, &hcl.Diagnostic{
		Severity: hcl.DiagWarning,
		Summary:  fmt.Sprintf(reason, args...),
		Subject:  location,
	})
}
