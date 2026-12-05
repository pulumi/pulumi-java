// Copyright 2022, Pulumi Corporation.  All rights reserved.

package java

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"net/url"
	"slices"
	"strings"
	tmplt "text/template"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
)

const DefaultGradleNexusPublishPluginVersion = "2.0.0"

func genGradleProject(
	pkg *schema.Package,
	packageInfo *PackageInfo,
	files fs,
	legacyBuildFiles bool,
) error {
	if err := gradleValidatePackage(pkg); err != nil {
		return err
	}

	ctx := newGradleTemplateContext(pkg, packageInfo, legacyBuildFiles)
	templates := map[string]string{
		"build.gradle":    buildGradleTemplate,
		"settings.gradle": settingsGradleTemplate,
	}
	for fileName, template := range templates {
		var buf bytes.Buffer
		if err := gradleTemplate(fileName, template).Execute(&buf, ctx); err != nil {
			return err
		}
		files.add(fileName, buf.Bytes())
	}
	return nil
}

func gradleTemplate(name string, text string) *tmplt.Template {
	funcs := tmplt.FuncMap{
		"groovyDescription": formatGroovyDescriptionLiteral,
	}
	for k, v := range predefinedFunctions {
		funcs[k] = v
	}
	return tmplt.Must(tmplt.New(name).Funcs(funcs).Option(MissingKeyErrorOption).Parse(text))
}

// formatGroovyDescriptionLiteral renders s as a Groovy dollar-slashy string
// literal ($/.../$) suitable for assignment in generated build.gradle files.
// Dollar-slashy strings are non-interpolating and preserve newlines and quotes
// without escaping. The only special sequence is "/$", which must be written
// as "/$/".
func formatGroovyDescriptionLiteral(s string) string {
	return "$/" + strings.ReplaceAll(s, "/$", "/$/") + "/$"
}

func gradleValidatePackage(pkg *schema.Package) error {
	validationErrors := []string{}

	if pkg.Description == "" {
		v := `"description" needs to be non-empty to satisfy POM validation rules`
		validationErrors = append(validationErrors, v)
	}

	if pkg.Repository == "" {
		v := `"repository" needs to be non-empty to satisfy POM validation rules; ` +
			`a valid example is "https://github.com/myorg/mypkg"`
		validationErrors = append(validationErrors, v)
	}

	if len(validationErrors) != 0 {
		msg := "Pulumi Package Schema has %d issues that obstruct generating a valid Gradle project:\n- %s"
		return fmt.Errorf(msg, len(validationErrors), strings.Join(validationErrors, "\n- "))
	}

	return nil
}

//go:embed settings.gradle.template
var settingsGradleTemplate string

//go:embed build.gradle.template
var buildGradleTemplate string

type gradleTemplateContext struct {
	Name                            string
	Version                         string
	GroupID                         string
	ProjectName                     string
	RootProjectName                 string
	ProjectURL                      string
	ProjectHomepageURL              string
	ProjectGitURL                   string
	ProjectDescription              string
	ProjectInceptionYear            string
	Repositories                    []string
	Dependencies                    map[string]string
	DeveloperID                     string
	DeveloperName                   string
	DeveloperEmail                  string
	LicenceName                     string
	LicenceURL                      string
	GradleNexusPublishPluginEnabled bool
	GradleNexusPublishPluginVersion string
	GradleTestJUnitPlatformEnabled  bool
	PluginDownloadURL               string
	Parameterization                *gradleTemplateParameterization
	ExtensionParameterization       *gradleTemplateParameterization
}

type gradleTemplateParameterization struct {
	Name    string
	Version string
	Value   string
}

func newGradleTemplateContext(
	pkg *schema.Package,
	packageInfo *PackageInfo,
	legacyBuildFiles bool,
) gradleTemplateContext {
	ctx := gradleTemplateContext{
		Name:                           pkg.Name,
		ProjectDescription:             pkg.Description,
		ProjectURL:                     pkg.Repository,
		ProjectHomepageURL:             pomHomepageURL(pkg),
		ProjectGitURL:                  formatGitURL(pkg.Repository),
		GradleTestJUnitPlatformEnabled: packageInfo.GradleTest == "JUnitPlatform",
		PluginDownloadURL:              pkg.PluginDownloadURL,
	}

	if pkg.Version != nil {
		ctx.Version = pkg.Version.String()
	} else {
		ctx.Version = "0.0.1"
	}

	if pkg.Parameterization != nil {
		ctx.Parameterization = &gradleTemplateParameterization{
			Name:    ctx.Name,
			Version: ctx.Version,
			Value:   base64.StdEncoding.EncodeToString(pkg.Parameterization.Parameter),
		}

		ctx.Name = pkg.Parameterization.BasePlugin.Name
		ctx.Version = pkg.Parameterization.BasePlugin.Version.String()
	}

	if pkg.ExtensionParameterization != nil {
		base := pkg.ExtensionParameterization.BaseProvider
		ctx.ExtensionParameterization = &gradleTemplateParameterization{
			Name:    ctx.Name,
			Version: ctx.Version,
			Value:   base64.StdEncoding.EncodeToString(pkg.ExtensionParameterization.Parameter),
		}

		ctx.Name = base.Name
		ctx.Version = base.Version.String()
	}

	/*
		For `legacyBuildFiles == true` we have the following behavior

		|-----------------------------------------|--------------------------------------|
		| PackageInfo                             | Behaviour                            |
		|-----------------------------------------|--------------------------------------|
		|                                         | no gradle file, default              |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle                      | gradle file without nexus plugin     |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle,                     | gradle file with nexus plugin, using |
		| gradleNexusPublishPluginVersion: 2.0.0  | default version of the plugin        |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle,                     | gradle file with nexus plugin, using |
		| gradleNexusPublishPluginVersion: $VER   | specified version of the plugin      |
		|-----------------------------------------|--------------------------------------|

		For `legacyBuildFiles == false` we have the following behavior, with the default
		being `buildFiles: gradle-nexus`:

		|-----------------------------------------|--------------------------------------|
		| PackageInfo                             | Behaviour                            |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: none                        | no gradle file                       |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle-nexus                | gradle file with nexus plugin, using |
		|                                         | the default version 2.0.0            |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle-nexus,               | gradle file with nexus plugin, using |
		| gradleNexusPublishPluginVersion: $VER   | version $VER                         |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle                      | gradle file without nexus plugin     |
		|-----------------------------------------|--------------------------------------|
		| buildFiles: gradle                      | gradle file with nexus plugin, using |
		| gradleNexusPublishPluginVersion: $VER   | specified version of the plugin      |
		|-----------------------------------------|--------------------------------------|

	*/
	if legacyBuildFiles {
		// In legacy mode, we require the user to provide the Gradle Nexus Publish Plugin version.
		if packageInfo.GradleNexusPublishPluginVersion != "" {
			ctx.GradleNexusPublishPluginEnabled = true
			ctx.GradleNexusPublishPluginVersion = packageInfo.GradleNexusPublishPluginVersion
		}
	} else if packageInfo.BuildFiles == "" || packageInfo.BuildFiles == "gradle-nexus" {
		version := DefaultGradleNexusPublishPluginVersion
		if packageInfo.GradleNexusPublishPluginVersion != "" {
			version = packageInfo.GradleNexusPublishPluginVersion
		}
		ctx.GradleNexusPublishPluginEnabled = true
		ctx.GradleNexusPublishPluginVersion = version
	} else if packageInfo.BuildFiles == "gradle" && packageInfo.GradleNexusPublishPluginVersion != "" {
		ctx.GradleNexusPublishPluginEnabled = true
		ctx.GradleNexusPublishPluginVersion = packageInfo.GradleNexusPublishPluginVersion
	}

	if packageInfo.Repositories != nil {
		ctx.Repositories = packageInfo.Repositories
		slices.Sort(ctx.Repositories)
	} else {
		ctx.Repositories = []string{}
	}

	if packageInfo.Dependencies != nil {
		ctx.Dependencies = packageInfo.Dependencies
	} else {
		ctx.Dependencies = map[string]string{}
	}

	if len(pkg.Dependencies) > 0 {
		dependencies := make(map[string]string, len(ctx.Dependencies)+len(pkg.Dependencies))
		for k, v := range ctx.Dependencies {
			dependencies[k] = v
		}
		for _, dep := range pkg.Dependencies {
			if dep.Version != nil {
				dependencies["com.pulumi:"+dep.Name] = dep.Version.String()
			}
		}
		ctx.Dependencies = dependencies
	}

	if pkg.License == "Apache-2.0" {
		ctx.LicenceName = "The Apache License, Version 2.0"
		ctx.LicenceURL = "http://www.apache.org/licenses/LICENSE-2.0.txt"
	}

	ctx.GroupID = packageInfo.BasePackage
	if ctx.GroupID == "" {
		ctx.GroupID = "com.pulumi"
	}

	if isPublishedByPulumi(pkg) {
		ctx.DeveloperID = "pulumi" //nolint:goconst
		ctx.DeveloperName = "Pulumi"
		ctx.DeveloperEmail = "support@pulumi.com"
		ctx.ProjectInceptionYear = "2022"
		ctx.ProjectName = fmt.Sprintf("pulumi-%s", ctx.Name)
	}

	if ctx.RootProjectName == "" {
		ctx.RootProjectName = packageInfo.BasePackageOrDefault() + pkg.Name
	}

	return ctx
}

func isPublishedByPulumi(pkg *schema.Package) bool {
	if strings.EqualFold(pkg.Publisher, "pulumi") {
		return true
	}

	u, err := url.Parse(pkg.Homepage)
	if err == nil {
		if strings.HasSuffix(u.Host, "pulumi.com") || u.Host == "pulumi.io" {
			return true
		}
	}

	return false
}

// pomHomepageURL is the POM's top-level <url>, which Maven Central shows as the
// package's home page. It falls back to the repository because POM validation
// requires a URL and not every schema sets homepage.
func pomHomepageURL(pkg *schema.Package) string {
	if pkg.Homepage != "" {
		return pkg.Homepage
	}
	return pkg.Repository
}

func formatGitURL(url string) string {
	if after, ok := strings.CutPrefix(url, "https://github.com/"); ok {
		return fmt.Sprintf("git@github.com/%s.git", after)
	}
	return url
}
