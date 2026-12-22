// Copyright 2022, Pulumi Corporation.  All rights reserved.

package java

import (
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"

	"github.com/pulumi/pulumi/pkg/v3/codegen"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model"
	"github.com/pulumi/pulumi/pkg/v3/codegen/pcl"
	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/contract"

	"github.com/pulumi/pulumi-java/pkg/codegen/java/names"
)

const rangeVariableName = "range"

type nameInfo int

func (nameInfo) Format(name string) string {
	return names.MakeValidIdentifier(name)
}

// lowerExpression amends the expression with intrinsics for Java generation.
func (g *generator) lowerExpression(expr model.Expression, typ model.Type) model.Expression {
	expr = pcl.RewritePropertyReferences(expr)
	applyPromises := false
	expr, diags := pcl.RewriteApplies(expr, nameInfo(0), applyPromises)
	contract.Assertf(len(diags) == 0, "unexpected diagnostics: %v", diags)
	expr, diags = pcl.RewriteConversions(expr, typ)
	g.diagnostics = append(g.diagnostics, diags...)
	return expr
}

func (g *generator) GetPrecedence(expr model.Expression) int {
	// TODO: Current values copied from C# that was copied from Node ;)
	// TODO(msh): Current values copied from Node, update based on
	// https://docs.microsoft.com/en-us/dotnet/csharp/language-reference/operators/
	switch expr := expr.(type) {
	case *model.ConditionalExpression:
		return 4
	case *model.BinaryOpExpression:
		switch expr.Operation {
		case hclsyntax.OpLogicalOr:
			return 5
		case hclsyntax.OpLogicalAnd:
			return 6
		case hclsyntax.OpEqual, hclsyntax.OpNotEqual:
			return 11
		case hclsyntax.OpGreaterThan, hclsyntax.OpGreaterThanOrEqual, hclsyntax.OpLessThan,
			hclsyntax.OpLessThanOrEqual:
			return 12
		case hclsyntax.OpAdd, hclsyntax.OpSubtract:
			return 14
		case hclsyntax.OpMultiply, hclsyntax.OpDivide, hclsyntax.OpModulo:
			return 15
		default:
			contract.Failf("unexpected binary expression %v", expr)
		}
	case *model.UnaryOpExpression:
		return 17
	case *model.FunctionCallExpression:
		return 20
	case *model.ForExpression, *model.IndexExpression, *model.RelativeTraversalExpression, *model.SplatExpression,
		*model.TemplateJoinExpression:
		return 20
	case *model.AnonymousFunctionExpression, *model.LiteralValueExpression, *model.ObjectConsExpression,
		*model.ScopeTraversalExpression, *model.TemplateExpression, *model.TupleConsExpression:
		return 22
	default:
		contract.Failf("unexpected expression %v of type %T", expr, expr)
	}
	return 0
}

func (g *generator) GenAnonymousFunctionExpression(w io.Writer, expr *model.AnonymousFunctionExpression) {
	switch len(expr.Signature.Parameters) {
	case 0:
		g.Fgen(w, "()")
	case 1:
		// rename the parameter to avoid conflicts existing variables
		// for example we could have data.applyValue(data -> data.result())
		// in this case we rename the parameter to _data
		// it becomes data.applyValue(_data -> _data.result())
		paramName := expr.Signature.Parameters[0].Name
		modifiedParamName := "_" + paramName
		modifier := func(x model.Expression) (model.Expression, hcl.Diagnostics) {
			if x, ok := x.(*model.ScopeTraversalExpression); ok && x.RootName == paramName {
				x.RootName = modifiedParamName
			}
			if x, ok := x.(*model.RelativeTraversalExpression); ok {
				if scope, ok := x.Source.(*model.ScopeTraversalExpression); ok && scope.RootName == paramName {
					scope.RootName = modifiedParamName
				}
			}
			return x, nil
		}

		_, diags := model.VisitExpression(expr.Body, model.IdentityVisitor, modifier)
		contract.Assertf(len(diags) == 0, "unexpected diagnostics when rewriting parameter name")
		g.Fgenf(w, "%s", modifiedParamName)
		g.Fgenf(w, " -> %v", expr.Body)
	default:
		g.Fgen(w, "values -> {\n")
		g.Indented(func() {
			for i, p := range expr.Signature.Parameters {
				g.Fgenf(w, "%svar %s = values.t%d;\n", g.Indent, p.Name, i+1)
			}
			g.Fgenf(w, "%sreturn %v;\n", g.Indent, expr.Body)
		})
		g.Fgenf(w, "%s}", g.Indent)
	}
}

func (g *generator) GenBinaryOpExpression(w io.Writer, expr *model.BinaryOpExpression) {
	if expr.Operation == hclsyntax.OpEqual || expr.Operation == hclsyntax.OpNotEqual {
		collection := expr.LeftOperand
		if isNullLiteral(collection) {
			collection = expr.RightOperand
		} else if !isNullLiteral(expr.RightOperand) {
			collection = nil
		}
		if collection != nil && getterDefaultsToEmpty(collection) {
			if expr.Operation == hclsyntax.OpNotEqual {
				g.Fgen(w, "!")
			}
			g.Fgenf(w, "%.20v.isEmpty()", collection)
			return
		}
	}
	if (expr.Operation == hclsyntax.OpEqual || expr.Operation == hclsyntax.OpNotEqual) &&
		(unwrapOptional(expr.LeftOperand.Type()).Equals(model.StringType) ||
			unwrapOptional(expr.RightOperand.Type()).Equals(model.StringType)) {
		// Java's == compares string identities, not their values. Use a null-safe comparison
		// unless the left operand is a non-optional string.
		if expr.Operation == hclsyntax.OpNotEqual {
			g.Fgen(w, "!")
		}
		if expr.LeftOperand.Type().Equals(model.StringType) {
			g.Fgenf(w, "%.20v.equals(%v)", expr.LeftOperand, expr.RightOperand)
		} else {
			g.Fgenf(w, "java.util.Objects.equals(%v, %v)", expr.LeftOperand, expr.RightOperand)
		}
		return
	}

	opstr, precedence := "", g.GetPrecedence(expr)
	switch expr.Operation {
	case hclsyntax.OpAdd:
		opstr = "+"
	case hclsyntax.OpDivide:
		opstr = "/"
	case hclsyntax.OpEqual:
		opstr = "=="
	case hclsyntax.OpGreaterThan:
		opstr = ">"
	case hclsyntax.OpGreaterThanOrEqual:
		opstr = ">="
	case hclsyntax.OpLessThan:
		opstr = "<"
	case hclsyntax.OpLessThanOrEqual:
		opstr = "<="
	case hclsyntax.OpLogicalAnd:
		opstr = "&&"
	case hclsyntax.OpLogicalOr:
		opstr = "||"
	case hclsyntax.OpModulo:
		opstr = "%"
	case hclsyntax.OpMultiply:
		opstr = "*"
	case hclsyntax.OpNotEqual:
		opstr = "!="
	case hclsyntax.OpSubtract:
		opstr = "-"
	default:
		opstr, precedence = ",", 1
	}

	g.Fgenf(w, "%.[1]*[2]v %[3]v %.[1]*[4]o", precedence, expr.LeftOperand, opstr, expr.RightOperand)
}

func (g *generator) GenConditionalExpression(w io.Writer, expr *model.ConditionalExpression) {
	g.Fgenf(w, "%.4o ? %.4v : %.4v", expr.Condition, expr.TrueResult, expr.FalseResult)
}

func (g *generator) GenForExpression(w io.Writer, expr *model.ForExpression) {
	collectionIsMap := false
	switch expr.Collection.Type().(type) {
	case *model.MapType, *model.ObjectType:
		collectionIsMap = true
	}

	var collBuf strings.Builder
	g.Fgenf(&collBuf, "%.20v", expr.Collection)
	collection := collBuf.String()

	substitutions := map[string]string{}
	for name, subst := range g.forVariableSubstitutions {
		substitutions[name] = subst
	}

	var param string
	switch {
	case collectionIsMap:
		param = "entry"
		if expr.KeyVariable != nil {
			substitutions[expr.KeyVariable.Name] = param + ".getKey()"
		}
		substitutions[expr.ValueVariable.Name] = param + ".getValue()"
		g.Fgenf(w, "%s.entrySet().stream().sorted(Map.Entry.comparingByKey())", collection)
	case expr.KeyVariable != nil:
		param = names.MakeValidIdentifier(expr.KeyVariable.Name)
		delete(substitutions, expr.KeyVariable.Name)
		substitutions[expr.ValueVariable.Name] = fmt.Sprintf("%s.get(%s)", collection, param)
		g.Fgenf(w, "IntStream.range(0, %s.size()).boxed()", collection)
	default:
		param = names.MakeValidIdentifier(expr.ValueVariable.Name)
		delete(substitutions, expr.ValueVariable.Name)
		g.Fgenf(w, "%s.stream()", collection)
	}

	prev := g.forVariableSubstitutions
	g.forVariableSubstitutions = substitutions
	defer func() { g.forVariableSubstitutions = prev }()

	if expr.Condition != nil {
		g.Fgenf(w, ".filter(%s -> %.v)", param, expr.Condition)
	}

	if expr.Key != nil {
		g.Fgenf(w, ".collect(Collectors.toMap(%s -> %.v, %s -> %.v))", param, expr.Key, param, expr.Value)
	} else {
		g.Fgenf(w, ".map(%s -> %.v).collect(Collectors.toList())", param, expr.Value)
	}
}

func (g *generator) genApply(w io.Writer, expr *model.FunctionCallExpression) {
	// Extract the list of outputs and the continuation expression from the `__apply` arguments.
	applyArgs, then := pcl.ParseApplyCall(expr)

	method := "applyValue"
	if traversesResource(then.Body) {
		method = "apply"
	}

	// Splats already consume Optional values directly. Other callbacks use PCL's
	// nullable representation, including comparisons with null.
	genArg := func(arg model.Expression) {
		if splat, ok := then.Body.(*model.SplatExpression); ok {
			if source, ok := splat.Source.(*model.ScopeTraversalExpression); ok && len(source.Traversal) == 1 {
				for i, parameter := range then.Signature.Parameters {
					if source.RootName == parameter.Name && applyArgs[i] == arg {
						g.Fgenf(w, "%.v", arg)
						return
					}
				}
			}
		}
		g.genNullableResourceValue(w, arg)
	}

	if len(applyArgs) == 1 {
		genArg(applyArgs[0])
		g.Fgenf(w, ".%s(%.v)", method, then)
	} else {
		// Otherwise, generate a call to `Output.tuple(...)`.
		g.Fgen(w, "Output.tuple(")
		for i, o := range applyArgs {
			if i > 0 {
				g.Fgen(w, ", ")
			}
			genArg(o)
		}

		g.Fgenf(w, ").%s(%.v)", method, then)
	}
}

// traversesResource reports whether expr reads a property of a resource. The Java getters of a resource return
// outputs, so an apply that returns such a property must flatten its result. PCL does not show this in the type of
// expr, because pcl.RewriteApplies resolves the outputs of every traversal part.
func traversesResource(expr model.Expression) bool {
	traversal, ok := expr.(*model.ScopeTraversalExpression)
	if !ok {
		return false
	}
	for _, part := range traversal.Parts[:len(traversal.Parts)-1] {
		if obj, ok := model.GetTraversableType(part).(*model.ObjectType); ok {
			for _, a := range obj.Annotations {
				if _, ok := a.(*schema.ResourceType); ok {
					return true
				}
			}
		}
	}
	return false
}

func (g *generator) genRange(w io.Writer, call *model.FunctionCallExpression, entries bool) {
	if entries {
		g.genNYI(w, "Range %.v %.v", call, entries)
		return
	}
	if len(call.Args) == 1 {
		g.Fgenf(w, "IntStream.range(0, %v)", call.Args[0])
	} else {
		g.Fgenf(w, "IntStream.range(%v, %v)", call.Args[0], call.Args[1])
	}
	g.Fgen(w, ".boxed().collect(Collectors.toList())")
}

// checks whether an expression is a template string making up a path
// for example "${siteDir}/${range.value}" which can be detected as input
// for fileAsset or archiveAsset and be converted to Paths.get(siteDir, range.value)
func isTemplatePathString(expr model.Expression) (bool, []model.Expression) {
	switch expr.(type) {
	case *model.TemplateExpression:
		allTextPartsAreSlashed := true
		var exprParts []model.Expression
		for _, part := range expr.(*model.TemplateExpression).Parts {
			lit, ok := part.(*model.LiteralValueExpression)
			if ok {
				// literal expression, check that it is a slash
				isTextLiteral := model.StringType.AssignableFrom(lit.Type())
				slash := isTextLiteral && (lit.Value.AsString() == "./" || lit.Value.AsString() == "/")
				allTextPartsAreSlashed = allTextPartsAreSlashed && slash
			} else {
				// any other expression
				exprParts = append(exprParts, part)
			}
		}
		return allTextPartsAreSlashed, exprParts
	default:
		return false, make([]model.Expression, 0)
	}
}

func (g *generator) genIntrinsic(w io.Writer, from model.Expression, to model.Type) {
	targetType := pcl.LowerConversion(from, to)
	output, isOutput := targetType.(*model.OutputType)
	if isOutput {
		targetType = output.ElementType
	}

	// Dynamic values land in Java as `Object` (e.g. from `Map<String, Object>.get`),
	// so converting to a concrete type needs an explicit cast for arithmetic to compile.
	// LowerConversion leaves a dynamic value's target as it is, so the target may still be
	// the union of a plain type and its eventual forms, such as `union(number, output(number))`.
	// Resolving the eventuals collapses that union to the plain type the cast needs.
	fromType := unwrapOptional(model.ResolveOutputs(from.Type()))
	if fromType == model.DynamicType {
		switch castType := model.ResolveOutputs(targetType); {
		case castType.Equals(model.NumberType):
			g.Fgenf(w, "((Number) %.v).doubleValue()", from)
			return
		case castType.Equals(model.IntType):
			g.Fgenf(w, "((Number) %.v).intValue()", from)
			return
		case castType.Equals(model.BoolType):
			g.Fgenf(w, "((Boolean) %.v)", from)
			return
		case castType.Equals(model.StringType):
			g.Fgenf(w, "((String) %.v)", from)
			return
		}
	}

	if targetType.Equals(model.NumberType) || targetType.Equals(model.IntType) {
		if schemaType, ok := pcl.GetSchemaForType(to); ok {
			if inputType, ok := schemaType.(*schema.InputType); ok {
				schemaType = inputType.ElementType
			}

			if expr, ok := from.(*model.LiteralValueExpression); ok {
				bf := expr.Value.AsBigFloat()
				if schemaType == schema.NumberType {
					if i, acc := bf.Int64(); acc == big.Exact {
						g.Fgenf(w, "%d.0", i)
						return
					}
					f, _ := bf.Float64()
					g.Fgenf(w, "%g", f)
					return
				}
				if schemaType == schema.IntType {
					i, _ := bf.Int64()
					g.Fgenf(w, "%d", i)
					return
				}
			}
		}
	}

	g.Fgenf(w, "%.v", from)
}

// genMultiArgumentInvokeArgs emits the inputs of a multiArgumentInputs invoke as positional
// arguments in schema order. The wire format is still a named property bag, so the generated SDK
// method packs these positional arguments back into that bag. Optional inputs that are omitted are
// emitted as `null`; every position is supplied so the call resolves to the single positional
// overload generated for the function.
func (g *generator) genMultiArgumentInvokeArgs(w io.Writer, expr *model.FunctionCallExpression) {
	var argsObject *model.ObjectConsExpression
	if ok, obj, _ := pcl.RecognizeTypedObjectCons(expr.Args[1]); ok {
		argsObject = obj
	} else if obj, ok := expr.Args[1].(*model.ObjectConsExpression); ok {
		argsObject = obj
	}

	values := map[string]model.Expression{}
	if argsObject != nil {
		for _, item := range argsObject.Items {
			if lit, ok := item.Key.(*model.LiteralValueExpression); ok {
				values[lit.Value.AsString()] = item.Value
			}
		}
	}

	for i, param := range pcl.SortedFunctionParameters(expr) {
		if i > 0 {
			g.Fgen(w, ", ")
		}
		if value, ok := values[param.Name]; ok {
			g.Fgenf(w, "%.v", value)
		} else {
			g.Fgen(w, "null")
		}
	}
}

func convertTargetSchemaType(t model.Type) (schema.Type, bool) {
	if union, ok := t.(*model.UnionType); ok {
		var candidates []schema.Type
		for _, annotation := range union.Annotations {
			if schemaType, ok := annotation.(schema.Type); ok {
				candidates = append(candidates, schemaType)
			}
		}
		if len(candidates) > 1 {
			return &schema.UnionType{ElementTypes: candidates}, true
		}
	}
	return pcl.GetSchemaForType(t)
}

func (g *generator) GenFunctionCallExpression(w io.Writer, expr *model.FunctionCallExpression) {
	switch expr.Name {
	case pcl.IntrinsicConvert:
		switch arg := expr.Args[0].(type) {
		case *model.ObjectConsExpression:
			if schemaType, ok := convertTargetSchemaType(expr.Signature.ReturnType); ok {
				g.genObjectConsExpression(w, arg, schemaType)
			} else {
				g.genObjectConsExpression(w, arg, &schema.MapType{ElementType: schema.StringType})
			}
		default:
			g.genIntrinsic(w, expr.Args[0], expr.Signature.ReturnType)
		}
	case pcl.IntrinsicApply:
		g.genApply(w, expr)
	case intrinsicOutput:
		g.Fgenf(w, "Output.of(%.v)", expr.Args[0])
	case "element":
		g.Fgenf(w, "%.20v.get(%.v)", expr.Args[0], expr.Args[1])
	case entriesBuiltin:
		switch model.ResolveOutputs(expr.Args[0].Type()).(type) {
		case *model.ListType, *model.TupleType:
			// TODO: does not work with java yet
			if call, ok := expr.Args[0].(*model.FunctionCallExpression); ok && call.Name == "range" {
				g.genRange(w, call, true)
				return
			}
			g.Fgenf(w, "%.20v.Select((v, k)", expr.Args[0])
			g.Fgenf(w, " => new { Key = k, Value = v })")
		default:
			g.Fgen(w, "entries(")
			g.genMapArg(w, expr.Args[0])
			g.Fgen(w, ")")
		}
	case "fileArchive":
		isTemplate, templateParts := isTemplatePathString(expr.Args[0])
		if isTemplate {
			// emit Paths.get(part1, part2 ... partN)
			g.Fgen(w, "new FileArchive(Paths.get(")
			for index, part := range templateParts {
				if index == len(templateParts)-1 {
					// last element, no trailing comma
					g.Fgenf(w, "%.v", part)
				} else {
					g.Fgenf(w, "%.v, ", part)
				}
			}
			g.Fgen(w, "))")
		} else {
			g.Fgenf(w, "new FileArchive(%.v)", expr.Args[0])
		}
	case "fileAsset":
		isTemplate, templateParts := isTemplatePathString(expr.Args[0])
		if isTemplate {
			// emit Paths.get(part1, part2 ... partN)
			g.Fgen(w, "new FileAsset(Paths.get(")
			for index, part := range templateParts {
				if index == len(templateParts)-1 {
					// last element, no trailing comma
					g.Fgenf(w, "%.v", part)
				} else {
					g.Fgenf(w, "%.v, ", part)
				}
			}
			g.Fgen(w, "))")
		} else {
			g.Fgenf(w, "new FileAsset(%.v)", expr.Args[0])
		}
	case "stringAsset":
		g.Fgenf(w, "new StringAsset(%.v)", expr.Args[0])
	case "remoteAsset":
		g.Fgenf(w, "new RemoteAsset(%.v)", expr.Args[0])
	case "assetArchive":
		g.Fgenf(w, "new AssetArchive(%.v)", expr.Args[0])
	case "remoteArchive":
		g.Fgenf(w, "new RemoteArchive(%.v)", expr.Args[0])
	case "file":
		g.Fgenf(w, "new String(Files.readAllBytes(Paths.get(%v)), StandardCharsets.UTF_8)", expr.Args[0])
	case "filebase64":
		g.Fgenf(w, "fileBase64(%v)", expr.Args[0])
	case "filebase64sha256":
		g.Fgenf(w, "fileBase64Sha256(%v)", expr.Args[0])
	case pcl.Invoke:
		fullyQualifiedType, funcName := g.functionImportDef(expr.Args[0])
		if !g.emittedTypeImportSymbols.Has(fullyQualifiedType) {
			// the fully qualified name isn't emitted
			// this means we need to use the fully qualified function name at call site
			funcName = fullyQualifiedType
		} else {
			parts := strings.Split(fullyQualifiedType, ".")
			funcName = parts[len(parts)-1] + "." + funcName
		}

		generateInvokeOptions := func() {
			if len(expr.Args) == 3 {
				if options, ok := expr.Args[2].(*model.ObjectConsExpression); ok {
					builderName := "InvokeOptions.builder()"
					if containsDependsOnInvokeOption(options) {
						// TODO: replace with `InvokeOutputOptions.builder()` once it's implemented
						// for that we need InvokeOutputOptions to not extend InvokeOptions
						builderName = "(new InvokeOutputOptions.Builder())"
					}
					g.Fgenf(w, ", %s", builderName)
					g.genNewline(w)
					g.Indented(func() {
						for _, item := range options.Items {
							key := pcl.LiteralValueString(item.Key)
							if key == "pluginDownloadUrl" {
								key = "pluginDownloadURL"
							}

							g.genIndent(w)
							if key == "dependsOn" {
								saved := g.currentResourcePropertyType
								g.currentResourcePropertyType = &schema.ArrayType{ElementType: schema.AnyType}
								g.Fgenf(w, "    .%s(%.v)", key, item.Value)
								g.currentResourcePropertyType = saved
							} else {
								g.Fgenf(w, "    .%s(%.v)", key, item.Value)
							}
							g.genNewline(w)
						}

						g.genIndent(w)
						g.Fgenf(w, "    .build()")
					})
				}
			}
		}

		functionSchema, foundFunction := g.findFunctionSchema(expr.Args[0])
		if foundFunction {
			g.Fprintf(w, "%s(", funcName)
			if expr.Signature.MultiArgumentInputs {
				g.genMultiArgumentInvokeArgs(w, expr)
			} else {
				invokeArgumentsExpr := expr.Args[1]
				switch invokeArgumentsExpr := invokeArgumentsExpr.(type) {
				case *model.ObjectConsExpression:
					argumentsExpr := invokeArgumentsExpr
					g.genObjectConsExpressionWithTypeName(w, argumentsExpr, functionSchema.Inputs)
				case *model.FunctionCallExpression:
					convertArgs, ok := invokeArgumentsExpr.Args[0].(*model.ObjectConsExpression)
					if ok && invokeArgumentsExpr.Name == pcl.IntrinsicConvert {
						g.genObjectConsExpressionWithTypeName(w, convertArgs, functionSchema.Inputs)
					}
				}
			}
			generateInvokeOptions()
			g.Fprint(w, ")")
			return
		}
		g.Fprintf(w, "%s(", funcName)
		isOutput, outArgs, _ := pcl.RecognizeOutputVersionedInvoke(expr)
		if isOutput {
			// typeName := g.argumentTypeNameWithSuffix(expr, outArgsTy, "Args")
			g.genObjectConsExpressionWithTypeName(w, outArgs, &schema.MapType{ElementType: schema.StringType})
		} else {
			invokeArgumentsExpr := expr.Args[1]
			switch invokeArgumentsExpr := invokeArgumentsExpr.(type) {
			case *model.ObjectConsExpression:
				argumentsExpr := invokeArgumentsExpr
				g.genObjectConsExpressionWithTypeName(w, argumentsExpr, &schema.MapType{ElementType: schema.StringType})
			}
		}
		generateInvokeOptions()
		g.Fprint(w, ")")
	case "join":
		g.Fgenf(w, "String.join(%v, %v)", expr.Args[0], expr.Args[1])
	case lengthBuiltin:
		argType := model.ResolveOutputs(expr.Args[0].Type())
		if model.StringType.AssignableFrom(argType) {
			g.Fgenf(w, "Strings.length(%.v)", expr.Args[0])
		} else if isSchemaObject(expr.Args[0]) {
			g.Fgenf(w, "toMap(%.v).size()", expr.Args[0])
		} else {
			g.Fgenf(w, "%.20v.size()", expr.Args[0])
		}
	case "lookup":
		g.Fgen(w, "lookup(")
		g.genMapArg(w, expr.Args[0])
		g.Fgenf(w, ", %.v, %.v)", expr.Args[1], expr.Args[2])
	case "range":
		g.genRange(w, expr, false)
	case "readFile":
		g.Fgenf(w, "readFile(%v)", expr.Args[0])
	case "readDir":
		g.Fgenf(w, "readDir(%.v)", expr.Args[0])
	case "secret":
		// We need to unset currentResourcePropertyType to make sure that tuple secrets are wrapped in [].
		// Otherwise, a secret [1, 2, 3] passed to `secret` would come out as `secret(1, 2, 3)`.
		oldType := g.currentResourcePropertyType
		g.currentResourcePropertyType = nil
		if _, isOutput := expr.Args[0].Type().(*model.OutputType); isOutput {
			g.Fgenf(w, "%.v.asSecret()", expr.Args[0])
		} else {
			g.Fgen(w, "Output.ofSecret(")
			g.Fgenf(w, "%.v", expr.Args[0])
			g.Fgen(w, ")")
		}
		g.currentResourcePropertyType = oldType
	case "unsecret":
		oldType := g.currentResourcePropertyType
		g.currentResourcePropertyType = nil
		g.Fgenf(w, "%.v.asPlaintext()", expr.Args[0])
		g.currentResourcePropertyType = oldType
	case "split":
		g.Fgenf(w, "Arrays.asList(%.20v.split(%v))", expr.Args[1], expr.Args[0])
	case "singleOrNone":
		g.Fgenf(w, "singleOrNone(%.v)", expr.Args[0])
	case "mimeType":
		g.Fgenf(w, "Files.probeContentType(%v)", expr.Args[0])
	case "base64encode", "toBase64":
		g.Fgenf(w, "Base64.getEncoder().encodeToString(%v.getBytes(StandardCharsets.UTF_8))", expr.Args[0])
	case "base64decode", "fromBase64":
		g.Fgenf(w, "new String(Base64.getDecoder().decode(%v), StandardCharsets.UTF_8)", expr.Args[0])
	case "toJSON":
		// Assumes SerializeJson is part of the SDK. When the argument contains outputs, use the
		// output-aware variant, which resolves nested outputs and propagates their secretness.
		serializeFn := "serializeJson"
		if model.ContainsOutputs(expr.Args[0].Type()) {
			serializeFn = "serializeJsonAwaitingOutputs"
		}
		g.Fgenf(w, "%s(", serializeFn)
		g.genNewline(w)
		g.Indented(func() {
			g.genIndent(w)
			g.genJSON(w, expr.Args[0])
		})
		g.Fgen(w, ")")
	case "sha1":
		// Assuming the existence of the following helper method located earlier in the preamble
		g.Fgenf(w, "computeSHA1(%v)", expr.Args[0])
	case "max", "min":
		args := expr.Args
		if expr.ExpandFinal {
			tuple, ok := args[len(args)-1].(*model.TupleConsExpression)
			if !ok {
				g.genNYI(w, "call %v with an expanded argument", expr.Name)
				return
			}
			args = append(append([]model.Expression{}, args[:len(args)-1]...), tuple.Expressions...)
		}
		// Math.max and Math.min take exactly two arguments, so nest the calls for more arguments.
		last := len(args) - 1
		for _, arg := range args[:last] {
			g.Fgenf(w, "Math.%s(%v, ", expr.Name, arg)
		}
		g.Fgenf(w, "%v%s", args[last], strings.Repeat(")", last))
	case "pulumiResourceName":
		g.Fgenf(w, "%.v.pulumiResourceName()", expr.Args[0])
	case "pulumiResourceType":
		g.Fgenf(w, "%.v.pulumiResourceType()", expr.Args[0])
	case "stack":
		g.Fgen(w, "Deployment.getInstance().getStackName()")
	case "project":
		g.Fgen(w, "Deployment.getInstance().getProjectName()")
	case "getOutput":
		g.Fgenf(w, "%v.output(%v)", expr.Args[0], expr.Args[1])
	case "organization":
		g.Fgen(w, "Deployment.getInstance().getOrganizationName()")
	case "cwd":
		g.Fgen(w, "System.getProperty(\"user.dir\")")
	case "rootDirectory":
		g.Fgen(w, "Deployment.getInstance().getRootDirectory()")
	default:
		g.genNYI(w, "call %v", expr.Name)
	}
}

func (g *generator) genJSON(w io.Writer, expr model.Expression) {
	switch expr := expr.(type) {
	case *model.ObjectConsExpression:
		g.Fgen(w, "jsonObject(")
		g.genNewline(w)
		g.Indented(func() {
			for index, item := range expr.Items {

				g.genIndent(w)
				g.Fgenf(w, "jsonProperty(%s, ", item.Key)
				g.genJSON(w, item.Value)
				g.Fgen(w, ")")
				if index < len(expr.Items)-1 {
					// elements
					g.Fgen(w, ",")
					g.genNewline(w)
				}
			}
		})
		g.genNewline(w)
		g.Fgenf(w, "%s)", g.Indent)
	case *model.TupleConsExpression:
		if len(expr.Expressions) == 1 {
			g.Fgen(w, "jsonArray(")
			g.genJSON(w, expr.Expressions[0])
			g.Fgen(w, ")")
			return
		}
		g.Fgen(w, "jsonArray(")
		g.genNewline(w)
		g.Indented(func() {
			for index, value := range expr.Expressions {
				g.genIndent(w)
				if index == len(expr.Expressions)-1 {
					// last element: no trailing comma
					g.genJSON(w, value)
					g.genNewline(w)
				} else {
					g.genJSON(w, value)
					g.Fgen(w, ", ")
					g.genNewline(w)
				}
			}
		})
		g.Fgenf(w, "%s)", g.Indent)

	default:
		g.Fgenf(w, "%.v", expr)
	}
}

func (g *generator) GenIndexExpression(w io.Writer, expr *model.IndexExpression) {
	_, objectLiteral := expr.Collection.(*model.ObjectConsExpression)
	if objectLiteral || g.isMapLikeType(unwrapOptional(model.ResolveOutputs(expr.Collection.Type()))) {
		g.Fgenf(w, "%v.get(%v)", expr.Collection, expr.Key)
		return
	}
	if isListLikeType(unwrapOptional(model.ResolveOutputs(expr.Collection.Type()))) {
		if g.isStringRangeKey(expr.Key) {
			g.Fgenf(w, "%v.get(Integer.parseInt(%v))", expr.Collection, expr.Key)
		} else {
			g.Fgenf(w, "%v.get(%v)", expr.Collection, expr.Key)
		}
		return
	}
	g.Fgenf(w, "%v[%v]", expr.Collection, expr.Key)
}

func (g *generator) isStringRangeKey(expr model.Expression) bool {
	traversal, ok := expr.(*model.ScopeTraversalExpression)
	if !ok || traversal.RootName != rangeVariableName || g.numericRangeIndex != "" {
		return false
	}
	if _, ok := g.forVariableSubstitutions[rangeVariableName]; ok {
		return false
	}
	rel := traversal.Traversal.SimpleSplit().Rel
	if len(rel) != 1 {
		return false
	}
	attr, ok := rel[0].(hcl.TraverseAttr)
	return ok && attr.Name == "key"
}

func (g *generator) genStringLiteral(w io.Writer, v string) {
	g.Fgenf(w, "%s", escapedJavaString(v))
}

// enumForType returns the underlying *schema.EnumType if t is an enum (possibly wrapped in
// Optional / Input / Union-with-primitive). Returns nil otherwise.
func enumForType(t schema.Type) *schema.EnumType {
	if t == nil {
		return nil
	}
	switch t := codegen.UnwrapType(t).(type) {
	case *schema.EnumType:
		return t
	case *schema.UnionType:
		for _, e := range t.ElementTypes {
			if enum := enumForType(e); enum != nil {
				return enum
			}
		}
	}
	return nil
}

// enumMemberRef renders a reference to the enum member whose value matches v, as a
// fully-qualified Java expression like "com.pulumi.enum_.enums.StringEnum.StringOne".
// Returns ("", false) if no element matches.
func enumMemberRef(enumType *schema.EnumType, v cty.Value) (string, bool) {
	var want interface{}
	switch v.Type() {
	case cty.String:
		want = v.AsString()
	case cty.Number:
		if i, acc := v.AsBigFloat().Int64(); acc == big.Exact {
			want = i
		} else {
			f, _ := v.AsBigFloat().Float64()
			want = f
		}
	default:
		return "", false
	}
	for _, el := range enumType.Elements {
		if enumValuesEqual(el.Value, want) {
			nameParts := strings.Split(enumType.Token, ":")
			if len(nameParts) != 3 {
				return "", false
			}
			pkg, module, typeName := nameParts[0], cleanModule(nameParts[1]), names.Title(nameParts[2])
			namespace := ""
			if enumType.PackageReference != nil {
				namespace = enumType.PackageReference.Namespace()
				// Resolve the module with the schema's moduleFormat, as SDK generation does, so the
				// reference matches the package the SDK puts the enum in.
				module = enumType.PackageReference.TokenToModule(enumType.Token)
			}
			importPath := pulumiEnumImport(pkg, module, typeName, namespace)
			elName := el.Name
			if elName == "" {
				elName = fmt.Sprintf("%v", el.Value)
			}
			memberName, err := names.MakeSafeEnumName(elName, typeName)
			if err != nil {
				return "", false
			}
			return importPath + "." + memberName, true
		}
	}
	return "", false
}

func enumValuesEqual(a, b interface{}) bool {
	af, aOk := toFloat64(a)
	bf, bOk := toFloat64(b)
	if aOk && bOk {
		return af == bf
	}
	if as, ok := a.(string); ok {
		if bs, ok := b.(string); ok {
			return as == bs
		}
	}
	return false
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

// pulumiEnumImport returns the fully-qualified Java name of an enum type.
func pulumiEnumImport(pkg, module, typeName, namespace string) string {
	if namespace == "" {
		namespace = pulumiToken
	}
	if ignoreModule(module) {
		return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg) + ".enums." + typeName
	}
	return "com." + sanitizeImport(namespace) + "." + sanitizeImport(pkg) + "." +
		sanitizeImport(module) + ".enums." + typeName
}

func (g *generator) GenLiteralValueExpression(w io.Writer, expr *model.LiteralValueExpression) {
	typ := expr.Type()
	if cns, ok := typ.(*model.ConstType); ok {
		typ = cns.Type
	}

	// If the destination resource property is an enum, emit the enum member
	// reference (e.g. StringEnum.StringOne) rather than the raw literal.
	if enumType := enumForType(g.currentResourcePropertyType); enumType != nil {
		if ref, ok := enumMemberRef(enumType, expr.Value); ok {
			g.Fgen(w, ref)
			return
		}
	}

	switch typ {
	case model.BoolType:
		g.Fgenf(w, "%v", expr.Value.True())
	case model.NoneType:
		g.Fgen(w, "null")
	case model.IntType:
		bf := expr.Value.AsBigFloat()
		i, _ := bf.Int64()
		if g.currentResourcePropertyType == schema.NumberType {
			g.Fgenf(w, "%d.0", i)
		} else {
			g.Fgenf(w, "%d", i)
		}
	case model.NumberType:
		bf := expr.Value.AsBigFloat()
		if i, acc := bf.Int64(); acc == big.Exact {
			if g.currentResourcePropertyType == schema.NumberType {
				g.Fgenf(w, "%d.0", i)
			} else {
				g.Fgenf(w, "%d", i)
			}
		} else {
			f, _ := bf.Float64()
			g.Fgenf(w, "%g", f)
		}
	case model.StringType:
		g.genStringLiteral(w, expr.Value.AsString())
	default:
		contract.Failf("unexpected literal type in GenLiteralValueExpression: %v (%v)", expr.Type(),
			expr.SyntaxNode().Range())
	}
}

func (g *generator) GenObjectConsExpression(w io.Writer, expr *model.ObjectConsExpression) {
	g.genObjectConsExpression(w, expr, g.currentResourcePropertyType)
}

func (g *generator) genObjectConsExpression(w io.Writer, expr *model.ObjectConsExpression, destType schema.Type) {
	g.genObjectConsExpressionWithTypeName(w, expr, destType)
}

// Returns the name of the type
func typeName(schemaType schema.Type) string {
	switch schemaType := schemaType.(type) {
	case *schema.ObjectType:
		objectType := schemaType
		fullyQualifiedTypeName := objectType.Token
		nameParts := strings.Split(fullyQualifiedTypeName, ":")
		return names.Title(nameParts[len(nameParts)-1])
	default:
		fullyQualifiedTypeName := schemaType.String()
		nameParts := strings.Split(fullyQualifiedTypeName, ":")
		return names.Title(nameParts[len(nameParts)-1])
	}
}

// fullyQualifiedInputTypeName computes the fully qualified Java import path for the given
// object type used as an input (i.e. *Args).
func (g *generator) fullyQualifiedInputTypeName(objectType *schema.ObjectType, typeName string) string {
	nameParts := strings.Split(objectType.Token, ":")
	contract.Assertf(len(nameParts) >= 3, "expected well-formed object type token, got %q", objectType.Token)
	pkg, module := nameParts[0], nameParts[1]
	pkg = extensionPackageName(pkg, objectType.PackageReference)
	namespace := ""
	if objectType.PackageReference != nil {
		namespace = objectType.PackageReference.Namespace()
	}
	return pulumiInputImport(pkg, module, typeName, namespace)
}

// Checks whether the type is an object type
func isObjectType(schemaType schema.Type) bool {
	switch schemaType.(type) {
	case *schema.ObjectType:
		return true
	default:
		return false
	}
}

// Changes currentResourcePropertyType during the execution scope of the exec function
func (g *generator) typedObjectExprScope(innerType schema.Type, exec func()) {
	reservedType := g.currentResourcePropertyType
	g.currentResourcePropertyType = innerType
	exec()
	g.currentResourcePropertyType = reservedType
}

// Reads the value of an object expression by its key.
// For example, if you had an object expression { "name": "john" },
// then readStringAttribute("name", expr) would return (true, "john")
func readStringAttribute(key string, expr *model.ObjectConsExpression) (bool, string) {
	for _, item := range expr.Items {
		if key == pcl.LiteralValueString(item.Key) {
			switch item.Value.(type) {
			case *model.LiteralValueExpression:
				return true, item.Value.(*model.LiteralValueExpression).Value.AsString()
			case *model.TemplateExpression:
				template := item.Value.(*model.TemplateExpression)
				if len(template.Parts) == 1 {
					firstPart := template.Parts[0]
					switch firstPart := firstPart.(type) {
					case *model.LiteralValueExpression:
						return true, firstPart.Value.AsString()
					}
				}
			}
		}
	}

	return false, ""
}

func pickTypeFromUnion(union *schema.UnionType, expr *model.ObjectConsExpression) schema.Type {
	foundDiscriminator, discriminator := readStringAttribute(union.Discriminator, expr)
	if foundDiscriminator {
		for _, unionType := range union.ElementTypes {
			if strings.Contains(typeName(unionType), discriminator) {
				return unionType
			}
		}
	}

	for _, unionType := range union.ElementTypes {
		if _, isArray := codegen.UnwrapType(unionType).(*schema.ArrayType); !isArray {
			return unionType
		}
	}

	// we did what we can, return the default
	return union.ElementTypes[0]
}

func (g *generator) genObjectConsExpressionWithTypeName(
	w io.Writer, expr *model.ObjectConsExpression, destType schema.Type,
) {
	switch destType := destType.(type) {
	case *schema.ObjectType:
		destTypeName := typeName(destType)
		objectProperties := make(map[string]schema.Type)
		for _, property := range destType.Properties {
			objectProperties[property.Name] = codegen.UnwrapType(property.Type)
		}

		if !strings.HasSuffix(destTypeName, "Args") {
			// nested object builders require the "Args" suffix
			// except for function arg types because
			// they already have that suffix
			destTypeName = destTypeName + "Args"
		}

		// If the import for this type was suppressed due to a name collision with another
		// package, fall back to using the fully qualified name at the usage site.
		if fq := g.fullyQualifiedInputTypeName(destType, destTypeName); !g.emittedTypeImportSymbols.Has(fq) {
			destTypeName = fq
		}

		constProperties := constPropertyNames(destType.Properties)

		g.Fgenf(w, "%s.builder()", destTypeName)
		g.genNewline(w)
		g.Indented(func() {
			for _, item := range expr.Items {
				propName := pcl.LiteralValueString(item.Key)
				if constProperties[propName] {
					continue
				}
				key := names.MakeValidIdentifier(names.LowerCamelCase(propName))
				attributeType := objectProperties[propName]
				g.genIndent(w)
				g.typedObjectExprScope(attributeType, func() {
					g.Fgenf(w, ".%s(%.v)", key, g.lowerExpression(item.Value, item.Value.Type()))
				})
				g.genNewline(w)
			}
			g.genIndent(w)
			g.Fgenf(w, ".build()")
		})
	case *schema.ArrayType:
		// recurse into inner type
		innerType := destType.ElementType
		g.genObjectConsExpressionWithTypeName(w, expr, innerType)
	case *schema.InputType:
		// recurse into inner type
		innerType := destType.ElementType
		g.genObjectConsExpressionWithTypeName(w, expr, innerType)
	case *schema.UnionType:
		union := destType
		innerType := pickTypeFromUnion(union, expr)
		g.genObjectConsExpressionWithTypeName(w, expr, innerType)
	default:
		// generate map, usually for tags of type Map<String, String>
		// Clear currentResourcePropertyType so nested expressions (e.g. tuple cons) generate
		// their own wrappers like List.of().
		savedType := g.currentResourcePropertyType
		g.currentResourcePropertyType = nil
		var elementType schema.Type
		if mapType, ok := destType.(*schema.MapType); ok && enumForType(mapType.ElementType) != nil {
			elementType = mapType.ElementType
		}
		genValue := func(value model.Expression) string {
			var b strings.Builder
			g.typedObjectExprScope(elementType, func() {
				g.Fgenf(&b, "%.v", value)
			})
			return b.String()
		}
		if len(expr.Items) == 1 {
			firstItem := expr.Items[0]
			// a map of one entry, generate a one-liner:
			g.Fgenf(w, "Map.of(%.v, %s)", firstItem.Key, genValue(firstItem.Value))
		} else {
			g.Fgen(w, "Map.ofEntries(\n")
			g.Indented(func() {
				for index, item := range expr.Items {
					if index == len(expr.Items)-1 {
						// Last item, no trailing comma
						g.Fgenf(w, "%sMap.entry(%.v, %s)\n", g.Indent, item.Key, genValue(item.Value))
					} else {
						g.Fgenf(w, "%sMap.entry(%.v, %s),\n", g.Indent, item.Key, genValue(item.Value))
					}
				}
			})
			g.Fgenf(w, "%s)", g.Indent)
		}
		g.currentResourcePropertyType = savedType
	}
}

func (g *generator) genRelativeTraversal(w io.Writer, traversal hcl.Traversal,
	parts []model.Traversable, root string,
) {
	hasParts := len(parts) >= len(traversal)+1
	fmt.Fprint(w, root)
	for i, part := range traversal {
		var sourceType model.Type
		if hasParts {
			sourceType = unwrapOptional(model.GetTraversableType(parts[i]))
		}

		var key cty.Value
		switch part := part.(type) {
		case hcl.TraverseAttr:
			key = cty.StringVal(part.Name)
		case hcl.TraverseIndex:
			key = part.Key
		default:
			contract.Failf("unexpected traversal part of type %T (%v)", part, part.SourceRange())
		}

		switch key.Type() {
		case cty.String:
			if g.isMapLikeType(sourceType) {
				g.Fgenf(w, ".get(%s)", escapedJavaString(key.AsString()))
			} else {
				// Match the getter names the SDK generator emits, which escape Java keywords (default -> default_).
				g.Fgenf(w, ".%s()", names.Ident(key.AsString()).AsProperty().Getter())
				if prop, ok := outputObjectProperty(sourceType, key.AsString()); ok && getterReturnsOptional(prop) {
					g.Fgen(w, ".orElse(null)")
				}
			}
		case cty.Number:
			idx, _ := key.AsBigFloat().Int64()
			if isListLikeType(sourceType) {
				g.Fgenf(w, ".get(%d)", idx)
			} else {
				g.Fgenf(w, "[%d]", idx)
			}
		default:
			contract.Failf("unexpected traversal key of type %T (%v)", key, key.AsString())
		}
	}
}

// isMapLikeType reports whether attribute access on this PCL type should lower
// to `.get("key")`. Most `*model.ObjectType` values keep generated `.attr()`
// getters — `object(...)` configs are synthesized as POJOs and `range`-style
// synthetic objects already use method accessors — but inline object literals
// are emitted as `java.util.Map`, so attribute access on those uses `.get()`.
// Callers must unwrap optionals first.
func (g *generator) isMapLikeType(t model.Type) bool {
	if _, ok := t.(*model.MapType); ok {
		return true
	}
	if objType, ok := t.(*model.ObjectType); ok {
		return g.objectLiteralTypes[objType]
	}
	return t == model.DynamicType
}

func isSchemaObject(expr model.Expression) bool {
	if call, ok := expr.(*model.FunctionCallExpression); ok && call.Name == pcl.IntrinsicConvert {
		expr = call.Args[0]
	}
	objType, ok := unwrapOptional(model.ResolveOutputs(expr.Type())).(*model.ObjectType)
	if !ok {
		return false
	}
	for _, annotation := range objType.Annotations {
		if _, ok := annotation.(*schema.ObjectType); ok {
			return true
		}
	}
	return false
}

func (g *generator) genMapArg(w io.Writer, expr model.Expression) {
	if isSchemaObject(expr) {
		g.Fgenf(w, "toMap(%.v)", expr)
	} else {
		g.Fgenf(w, "%.v", expr)
	}
}

// isListLikeType reports whether numeric indexing on a value of this PCL type
// should be lowered to `.get(idx)` (Java `List`) rather than `[idx]` (array).
// Callers must unwrap optionals first.
func isListLikeType(t model.Type) bool {
	switch t.(type) {
	case *model.ListType, *model.TupleType:
		return true
	}
	return false
}

// unwrapOptional strips a `union(T, none)` wrapper the PCL binder applies to
// nullable property types, returning T. Non-optional unions and non-unions pass
// through unchanged.
func unwrapOptional(t model.Type) model.Type {
	u, ok := t.(*model.UnionType)
	if !ok {
		return t
	}
	var inner model.Type
	for _, arm := range u.ElementTypes {
		if arm == model.NoneType {
			continue
		}
		if inner != nil {
			return t
		}
		inner = arm
	}
	if inner == nil {
		return t
	}
	return inner
}

func outputObjectProperty(t model.Type, name string) (*schema.Property, bool) {
	objType, ok := t.(*model.ObjectType)
	if !ok {
		return nil, false
	}
	schemaType, ok := model.GetObjectTypeAnnotation[*schema.ObjectType](objType)
	if !ok || schemaType.IsInputShape() {
		return nil, false
	}
	if _, isResource := model.GetObjectTypeAnnotation[*pcl.ResourceAnnotation](objType); isResource {
		return nil, false
	}
	return schemaType.Property(name)
}

func getterReturnsOptional(prop *schema.Property) bool {
	optional, ok := prop.Type.(*schema.OptionalType)
	if !ok {
		return false
	}
	switch optional.ElementType.(type) {
	case *schema.ArrayType, *schema.MapType:
		return false
	}
	return true
}

func isNullLiteral(expr model.Expression) bool {
	literal, ok := expr.(*model.LiteralValueExpression)
	return ok && literal.Value.IsNull()
}

func getterDefaultsToEmpty(expr model.Expression) bool {
	var traversal hcl.Traversal
	var parts []model.Traversable
	switch expr := expr.(type) {
	case *model.ScopeTraversalExpression:
		traversal, parts = expr.Traversal.SimpleSplit().Rel, expr.Parts
	case *model.RelativeTraversalExpression:
		traversal, parts = expr.Traversal, expr.Parts
	default:
		return false
	}
	if len(traversal) == 0 || len(parts) < len(traversal)+1 {
		return false
	}
	attr, ok := traversal[len(traversal)-1].(hcl.TraverseAttr)
	if !ok {
		return false
	}
	sourceType := unwrapOptional(model.GetTraversableType(parts[len(traversal)-1]))
	prop, ok := outputObjectProperty(sourceType, attr.Name)
	if !ok {
		return false
	}
	optional, ok := prop.Type.(*schema.OptionalType)
	if !ok {
		return false
	}
	switch optional.ElementType.(type) {
	case *schema.ArrayType, *schema.MapType:
		return true
	}
	return false
}

func (g *generator) GenRelativeTraversalExpression(w io.Writer, expr *model.RelativeTraversalExpression) {
	var buf strings.Builder
	g.Fgenf(&buf, "%.20v", expr.Source)
	g.genRelativeTraversal(w, expr.Traversal, expr.Parts, buf.String())
}

func (g *generator) GenScopeTraversalExpression(w io.Writer, expr *model.ScopeTraversalExpression) {
	if subst, ok := g.forVariableSubstitutions[expr.RootName]; ok {
		g.genRelativeTraversal(w, expr.Traversal.SimpleSplit().Rel, expr.Parts, subst)
		return
	}
	if g.numericRangeIndex != "" && expr.RootName == rangeVariableName {
		rel := expr.Traversal.SimpleSplit().Rel
		if len(rel) == 1 {
			if attr, ok := rel[0].(hcl.TraverseAttr); ok && (attr.Name == "key" || attr.Name == "value") {
				g.Fgen(w, g.numericRangeIndex)
				return
			}
		}
	}
	rootName := names.MakeValidIdentifier(expr.RootName)
	g.genRelativeTraversal(w, expr.Traversal.SimpleSplit().Rel, expr.Parts, rootName)
}

func (g *generator) genNullableResourceValue(w io.Writer, expr model.Expression) {
	g.Fgenf(w, "%.v", expr)
	for {
		conversion, ok := expr.(*model.FunctionCallExpression)
		if !ok || conversion.Name != pcl.IntrinsicConvert {
			break
		}
		expr = conversion.Args[0]
	}
	if traversal, ok := expr.(*model.ScopeTraversalExpression); ok && isOptionalResourceProperty(traversal) {
		g.Fgen(w, ".applyValue(_v -> _v.orElse(null))")
	}
}

func isOptionalResourceProperty(expr *model.ScopeTraversalExpression) bool {
	if len(expr.Traversal) != 2 || len(expr.Parts) != 2 {
		return false
	}
	resource, ok := expr.Parts[0].(*pcl.Resource)
	if !ok || resource.Options != nil && resource.Options.Range != nil {
		return false
	}
	union, ok := model.ResolveOutputs(model.GetTraversableType(expr.Parts[1])).(*model.UnionType)
	if !ok {
		return false
	}
	for _, t := range union.ElementTypes {
		if t == model.NoneType {
			return true
		}
	}
	return false
}

func (g *generator) GenSplatExpression(w io.Writer, expr *model.SplatExpression) {
	sourceType := model.ResolveOutputs(expr.Source.Type())
	innerType := unwrapOptional(sourceType)
	if innerType != sourceType && isListLikeType(innerType) {
		g.Fgenf(w, "%.20v.orElse(Arrays.asList()).stream().map(element -> element%.v).collect(Collectors.toList())",
			expr.Source, expr.Each)
		return
	}
	g.Fgenf(w, "%.20v.stream().map(element -> element%.v).collect(Collectors.toList())", expr.Source, expr.Each)
}

func (g *generator) GenTemplateJoinExpression(w io.Writer, _ *model.TemplateJoinExpression) {
	g.genNYI(w, "TemplateJoinExpression")
}

// Generates an array of elements where each element is of type Union<Object1, Object2, ..., ObjectN>
func (g *generator) genArrayOfUnion(w io.Writer, union *schema.UnionType, exprs []*model.ObjectConsExpression) {
	if len(exprs) > 0 {
		if len(exprs) == 1 {
			// simple case, just write the first element
			objectType := pickTypeFromUnion(union, exprs[0])
			g.genObjectConsExpression(w, exprs[0], objectType)
			return
		}

		// Write multiple list elements
		g.Fgenf(w, "%s\n", g.Indent)
		g.Indented(func() {
			for index, expr := range exprs {
				objectType := pickTypeFromUnion(union, expr)
				if index == 0 {
					// first expression, no need for a new line
					g.genIndent(w)
					g.genObjectConsExpression(w, expr, objectType)
					g.Fgen(w, ",")
				} else if index == len(exprs)-1 {
					// last element, no trailing comma
					g.genNewline(w)
					g.genIndent(w)
					g.genObjectConsExpression(w, expr, objectType)
				} else {
					// elements in between: new line and trailing comma
					g.genNewline(w)
					g.genIndent(w)
					g.genObjectConsExpression(w, expr, objectType)
					g.Fgen(w, ",")
				}
			}
		})
	}
}

// Returns whether the Union type has elements only of type Object
func unionOfObjectTypes(union *schema.UnionType) bool {
	for _, unionType := range union.ElementTypes {
		if !isObjectType(unionType) {
			return false
		}
	}
	return true
}

// GenTupleConsExpression generates a list of expressions
func (g *generator) GenTupleConsExpression(w io.Writer, expr *model.TupleConsExpression) {
	// Make special case for Array<Union<ObjectType1, ObjectType2, ..., ObjectTypeN>>
	switch g.currentResourcePropertyType.(type) {
	case *schema.ArrayType:
		arrayType := g.currentResourcePropertyType.(*schema.ArrayType)
		elementType := arrayType.ElementType
		switch elementType.(type) {
		case *schema.UnionType:
			union := elementType.(*schema.UnionType)
			if unionOfObjectTypes(union) {
				var objectExprs []*model.ObjectConsExpression
				for _, item := range expr.Expressions {
					objectExprs = append(objectExprs, item.(*model.ObjectConsExpression))
				}
				g.genArrayOfUnion(w, union, objectExprs)
				return
			}
		}
	}

	wrapInList := true
	if g.currentResourcePropertyType != nil {
		if _, isArray := codegen.UnwrapType(g.currentResourcePropertyType).(*schema.ArrayType); isArray {
			wrapInList = false
		}
	}

	closeList := func() {
		if wrapInList {
			g.Fgen(w, ")")
		}
	}

	if wrapInList {
		// Arrays.asList() is used instead of List.of() because List.of() does not permit null elements.
		// Elements may be null at runtime even if not literal nulls (e.g. variables).
		g.Fgen(w, "Arrays.asList(")
	}

	nullCast := "(Object) null"
	if wrapInList {
		if elementType := tupleElementTypeName(expr); elementType != "" {
			nullCast = "(" + elementType + ") null"
		}
	}

	// Generate each element against the array's element type, so that an
	// element is typed the same way a scalar property would be (for example,
	// a string literal in a list of enums becomes the enum member).
	genElement := func(w io.Writer, value model.Expression) {
		g.genNullableTupleElement(w, value, nullCast)
	}
	if arrayType, ok := codegen.UnwrapType(g.currentResourcePropertyType).(*schema.ArrayType); ok {
		genElement = func(w io.Writer, value model.Expression) {
			g.typedObjectExprScope(codegen.UnwrapType(arrayType.ElementType), func() {
				g.genNullableTupleElement(w, value, nullCast)
			})
		}
	}

	if len(expr.Expressions) == 0 {
		closeList()
		return
	}

	if len(expr.Expressions) == 1 {
		genElement(w, expr.Expressions[0])
		closeList()
		return
	}

	// Write multiple list elements
	g.Fgenf(w, "%s\n", g.Indent)
	g.Indented(func() {
		for index, value := range expr.Expressions {
			if index == 0 {
				g.Fgenf(w, "%s", g.Indent)
				genElement(w, value)
				g.Fgen(w, ",")
			} else if index == len(expr.Expressions)-1 {
				g.Fgenf(w, "\n%s", g.Indent)
				genElement(w, value)
			} else {
				g.Fgenf(w, "\n%s", g.Indent)
				genElement(w, value)
				g.Fgen(w, ",")
			}
		}
	})

	closeList()
}

// genNullableTupleElement generates a tuple element, casting null literals with
// nullCast to avoid ambiguity with varargs in Arrays.asList() and to type the list.
func (g *generator) genNullableTupleElement(w io.Writer, expr model.Expression, nullCast string) {
	if lit, ok := expr.(*model.LiteralValueExpression); ok && lit.Value.IsNull() {
		g.Fgen(w, nullCast)
	} else {
		g.Fgenf(w, "%.v", expr)
	}
}

func tupleElementTypeName(expr *model.TupleConsExpression) string {
	typeName := ""
	for _, element := range expr.Expressions {
		if lit, ok := element.(*model.LiteralValueExpression); ok && lit.Value.IsNull() {
			continue
		}
		elementType := model.ResolveOutputs(element.Type())
		if constType, ok := elementType.(*model.ConstType); ok {
			elementType = constType.Type
		}
		if !isScalarType(elementType) {
			return ""
		}
		name := javaErasedTypeName(elementType)
		if typeName == "" {
			typeName = name
		} else if typeName != name {
			return ""
		}
	}
	return typeName
}

func isScalarType(t model.Type) bool {
	switch unwrapOptional(t) {
	case model.BoolType, model.IntType, model.NumberType, model.StringType:
		return true
	}
	return false
}

func (g *generator) GenUnaryOpExpression(w io.Writer, expr *model.UnaryOpExpression) {
	var opstr string
	switch expr.Operation {
	case hclsyntax.OpLogicalNot:
		opstr = "!"
	case hclsyntax.OpNegate:
		opstr = "-"
	default:
		g.genNYI(w, "GenUnaryOpExpression")
		return
	}
	precedence := g.GetPrecedence(expr)
	g.Fgenf(w, "%[2]v%.[1]*[3]v", precedence, opstr, expr.Operand)
}
