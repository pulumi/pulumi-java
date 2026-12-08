package java

import (
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model"
	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/model/format"
	"github.com/stretchr/testify/assert"
)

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
