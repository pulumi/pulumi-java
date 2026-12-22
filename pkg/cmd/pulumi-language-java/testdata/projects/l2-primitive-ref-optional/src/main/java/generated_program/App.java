package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.optionalprimitiveref.Resource;
import com.pulumi.optionalprimitiveref.ResourceArgs;
import com.pulumi.optionalprimitiveref.inputs.DataArgs;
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
        var setRes = new Resource("setRes", ResourceArgs.builder()
            .data(DataArgs.builder()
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
                .build())
            .optionalData(DataArgs.builder()
                .string("optional parent")
                .build())
            .build());

        var unsetRes = new Resource("unsetRes", ResourceArgs.builder()
            .data(DataArgs.builder()
                .build())
            .build());

        var fromNestedOptional = new Resource("fromNestedOptional", ResourceArgs.builder()
            .data(DataArgs.builder()
                .string(setRes.optionalData().applyValue(_v -> _v.orElse(null)).applyValue(_optionalData -> _optionalData.string().orElse(null)))
                .build())
            .build());

        ctx.export("setBoolean", setRes.data().applyValue(_data -> _data.boolean_().orElse(null)));
        ctx.export("setFloat", setRes.data().applyValue(_data -> _data.float_().orElse(null)));
        ctx.export("setInteger", setRes.data().applyValue(_data -> _data.integer().orElse(null)));
        ctx.export("setString", setRes.data().applyValue(_data -> _data.string().orElse(null)));
        ctx.export("setNumberArray", setRes.data().applyValue(_data -> _data.numberArray()));
        ctx.export("setBooleanMap", setRes.data().applyValue(_data -> _data.booleanMap()));
        ctx.export("unsetBoolean", unsetRes.data().applyValue(_data -> _data.boolean_().orElse(null) == null ? "null" : "not null"));
        ctx.export("unsetFloat", unsetRes.data().applyValue(_data -> _data.float_().orElse(null) == null ? "null" : "not null"));
        ctx.export("unsetInteger", unsetRes.data().applyValue(_data -> _data.integer().orElse(null) == null ? "null" : "not null"));
        ctx.export("unsetString", unsetRes.data().applyValue(_data -> java.util.Objects.equals(_data.string().orElse(null), null) ? "null" : "not null"));
        ctx.export("unsetNumberArray", unsetRes.data().applyValue(_data -> _data.numberArray().isEmpty() ? "null" : "not null"));
        ctx.export("unsetBooleanMap", unsetRes.data().applyValue(_data -> _data.booleanMap().isEmpty() ? "null" : "not null"));
        ctx.export("setOptionalData", setRes.optionalData().applyValue(_v -> _v.orElse(null)).applyValue(_optionalData -> _optionalData == null ? "null" : "not null"));
        ctx.export("unsetOptionalData", unsetRes.optionalData().applyValue(_v -> _v.orElse(null)).applyValue(_optionalData -> _optionalData == null ? "null" : "not null"));
        ctx.export("tupleOfOptional", Arrays.asList(        
            setRes.data().applyValue(_data -> _data.string().orElse(null)),
            unsetRes.data().applyValue(_data -> _data.string().orElse(null))));
        final var optionalLists = Arrays.asList(        
            setRes.data().applyValue(_data -> _data.numberArray()),
            unsetRes.data().applyValue(_data -> _data.numberArray()));

        var fromOptionalLists = new Resource("fromOptionalLists", ResourceArgs.builder()
            .data(DataArgs.builder()
                .numberArray(optionalLists.get(0))
                .build())
            .build());

    }
}
