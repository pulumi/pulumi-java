package java

import (
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model/format"
	"github.com/pulumi/pulumi/pkg/v3/codegen/pcl"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestOptionalResourceValueContexts(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		list    bool
		context string
		want    string
	}{
		{"export", false, "export", "resource.value()"},
		{"input", false, "input", "resource.value().applyValue(_v -> _v.orElse(null))"},
		{"converted input", false, "converted input", "resource.value().applyValue(_v -> _v.orElse(null))"},
		{"null comparison", false, "comparison", "resource.value().applyValue(_v -> _v.orElse(null))" +
			".applyValue(_value -> java.util.Objects.equals(_value, null))"},
		{"optional splat", false, "splat", "resource.value().applyValue(_value -> _value.stream()" +
			".map(element -> element).collect(Collectors.toList()))"},
		{"optional list splat", true, "splat", "resource.value().applyValue(_value -> " +
			"_value.orElse(Arrays.asList()).stream().map(element -> element).collect(Collectors.toList()))"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var typ model.Type = model.StringType
			if tt.list {
				typ = model.NewListType(typ)
			}
			typ = model.NewOptionalType(typ)
			outputType := model.NewOutputType(typ)
			resource := &pcl.Resource{VariableType: model.NewObjectType(map[string]model.Type{"value": outputType})}
			value := &model.ScopeTraversalExpression{
				RootName:  "resource",
				Traversal: hcl.Traversal{hcl.TraverseRoot{Name: "resource"}, hcl.TraverseAttr{Name: "value"}},
				Parts:     []model.Traversable{resource, outputType},
			}
			g := &generator{}
			g.Formatter = format.NewFormatter(g)
			var result strings.Builder
			switch tt.context {
			case "export":
				g.Fgenf(&result, "%v", value)
			case "input":
				g.genNullableResourceValue(&result, value)
			case "converted input":
				g.genNullableResourceValue(&result, pcl.NewConvertCall(value, outputType))
			default:
				parameter := &model.Variable{Name: "value", VariableType: typ}
				source := &model.ScopeTraversalExpression{
					RootName: "value", Traversal: hcl.Traversal{hcl.TraverseRoot{Name: "value"}},
					Parts: []model.Traversable{parameter},
				}
				var body model.Expression
				if tt.context == "comparison" {
					body = &model.BinaryOpExpression{
						LeftOperand: source, RightOperand: &model.LiteralValueExpression{Value: cty.NullVal(cty.DynamicPseudoType)},
						Operation: hclsyntax.OpEqual,
					}
				} else {
					body = &model.SplatExpression{Source: source, Each: &model.ScopeTraversalExpression{
						Traversal: hcl.Traversal{hcl.TraverseRoot{Name: ""}},
						Parts:     []model.Traversable{&model.SplatVariable{}},
					}}
				}
				then := &model.AnonymousFunctionExpression{
					Signature: model.StaticFunctionSignature{
						Parameters: []model.Parameter{{Name: "value", Type: typ}}, ReturnType: model.DynamicType,
					},
					Parameters: []*model.Variable{parameter}, Body: body,
				}
				g.genApply(&result, pcl.NewApplyCall([]model.Expression{value}, then))
			}
			assert.Equal(t, tt.want, result.String())
		})
	}
}

func TestStringEquality(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name        string
		left, right model.Type
		op          *hclsyntax.Operation
		want        string
	}{
		{"equal", model.StringType, model.StringType, hclsyntax.OpEqual, "left.equals(right)"},
		{"not equal", model.StringType, model.StringType, hclsyntax.OpNotEqual, "!left.equals(right)"},
		{
			"optional", model.NewOptionalType(model.StringType), model.StringType,
			hclsyntax.OpEqual, "java.util.Objects.equals(left, right)",
		},
		{"null left", model.NoneType, model.StringType, hclsyntax.OpEqual, "java.util.Objects.equals(left, right)"},
		{"null right", model.StringType, model.NoneType, hclsyntax.OpNotEqual, "!left.equals(right)"},
		{
			"optional not equal", model.NewOptionalType(model.StringType), model.StringType,
			hclsyntax.OpNotEqual, "!java.util.Objects.equals(left, right)",
		},
		{"dynamic left", model.DynamicType, model.StringType, hclsyntax.OpEqual, "java.util.Objects.equals(left, right)"},
		{"numbers", model.NumberType, model.NumberType, hclsyntax.OpEqual, "left == right"},
		{"booleans", model.BoolType, model.BoolType, hclsyntax.OpNotEqual, "left != right"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			variable := func(name string, typ model.Type) model.Expression {
				return &model.ScopeTraversalExpression{
					RootName:  name,
					Traversal: hcl.Traversal{hcl.TraverseRoot{Name: name}},
					Parts:     []model.Traversable{&model.Variable{Name: name, VariableType: typ}},
				}
			}
			g := &generator{}
			g.Formatter = format.NewFormatter(g)
			var result strings.Builder
			g.GenBinaryOpExpression(&result, &model.BinaryOpExpression{
				LeftOperand:  variable("left", tt.left),
				RightOperand: variable("right", tt.right),
				Operation:    tt.op,
			})
			assert.Equal(t, tt.want, result.String())
		})
	}
}
