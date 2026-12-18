package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Map;
import java.io.File;
import java.nio.file.Files;
import java.nio.file.Paths;

public class App {
    public static void main(String[] args) {
        Pulumi.run(App::stack);
    }

    public static void stack(Context ctx) {
        var unsetA = new com.pulumi.optionalprimitive.Resource("unsetA");

        var unsetB = new com.pulumi.optionalprimitive.Resource("unsetB", com.pulumi.optionalprimitive.ResourceArgs.builder()
            .boolean_(unsetA.boolean_().applyValue(_v -> _v.orElse(null)))
            .float_(unsetA.float_().applyValue(_v -> _v.orElse(null)))
            .integer(unsetA.integer().applyValue(_v -> _v.orElse(null)))
            .string(unsetA.string().applyValue(_v -> _v.orElse(null)))
            .numberArray(unsetA.numberArray().applyValue(_v -> _v.orElse(null)))
            .booleanMap(unsetA.booleanMap().applyValue(_v -> _v.orElse(null)))
            .build());

        ctx.export("unsetBoolean", unsetB.boolean_().applyValue(_v -> _v.orElse(null)).applyValue(_boolean_ -> _boolean_ == null ? "null" : "not null"));
        ctx.export("unsetFloat", unsetB.float_().applyValue(_v -> _v.orElse(null)).applyValue(_float_ -> _float_ == null ? "null" : "not null"));
        ctx.export("unsetInteger", unsetB.integer().applyValue(_v -> _v.orElse(null)).applyValue(_integer -> _integer == null ? "null" : "not null"));
        ctx.export("unsetString", unsetB.string().applyValue(_v -> _v.orElse(null)).applyValue(_string -> java.util.Objects.equals(_string, null) ? "null" : "not null"));
        ctx.export("unsetNumberArray", unsetB.numberArray().applyValue(_v -> _v.orElse(null)).applyValue(_numberArray -> _numberArray == null ? "null" : "not null"));
        ctx.export("unsetBooleanMap", unsetB.booleanMap().applyValue(_v -> _v.orElse(null)).applyValue(_booleanMap -> _booleanMap == null ? "null" : "not null"));
        var setA = new com.pulumi.optionalprimitive.Resource("setA", com.pulumi.optionalprimitive.ResourceArgs.builder()
            .boolean_(true)
            .float_(3.14)
            .integer(42)
            .string("hello")
            .numberArray(            
                -1.0,
                0.0,
                1.0)
            .booleanMap(Map.ofEntries(
                Map.entry("t", true),
                Map.entry("f", false)
            ))
            .build());

        var setB = new com.pulumi.optionalprimitive.Resource("setB", com.pulumi.optionalprimitive.ResourceArgs.builder()
            .boolean_(setA.boolean_().applyValue(_v -> _v.orElse(null)))
            .float_(setA.float_().applyValue(_v -> _v.orElse(null)))
            .integer(setA.integer().applyValue(_v -> _v.orElse(null)))
            .string(setA.string().applyValue(_v -> _v.orElse(null)))
            .numberArray(setA.numberArray().applyValue(_v -> _v.orElse(null)))
            .booleanMap(setA.booleanMap().applyValue(_v -> _v.orElse(null)))
            .build());

        var sourcePrimitive = new com.pulumi.primitive.Resource("sourcePrimitive", com.pulumi.primitive.ResourceArgs.builder()
            .boolean_(true)
            .float_(3.14)
            .integer(42)
            .string("hello")
            .numberArray(            
                -1.0,
                0.0,
                1.0)
            .booleanMap(Map.ofEntries(
                Map.entry("t", true),
                Map.entry("f", false)
            ))
            .build());

        var fromPrimitive = new com.pulumi.optionalprimitive.Resource("fromPrimitive", com.pulumi.optionalprimitive.ResourceArgs.builder()
            .boolean_(sourcePrimitive.boolean_())
            .float_(sourcePrimitive.float_())
            .integer(sourcePrimitive.integer())
            .string(sourcePrimitive.string())
            .numberArray(sourcePrimitive.numberArray())
            .booleanMap(sourcePrimitive.booleanMap())
            .build());

        ctx.export("setBoolean", setB.boolean_().applyValue(_v -> _v.orElse(null)));
        ctx.export("setFloat", setB.float_().applyValue(_v -> _v.orElse(null)));
        ctx.export("setInteger", setB.integer().applyValue(_v -> _v.orElse(null)));
        ctx.export("setString", setB.string().applyValue(_v -> _v.orElse(null)));
        ctx.export("setNumberArray", setB.numberArray().applyValue(_v -> _v.orElse(null)));
        ctx.export("setBooleanMap", setB.booleanMap().applyValue(_v -> _v.orElse(null)));
    }
}
