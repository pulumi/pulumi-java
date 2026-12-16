package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.refref.Resource;
import com.pulumi.refref.ResourceArgs;
import com.pulumi.refref.inputs.DataArgs;
import com.pulumi.refref.inputs.InnerDataArgs;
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
        // Check we can index into properties of objects returned in outputs, this is similar to ref-ref but 
        // we index into the outputs
        var res = new Resource("res", ResourceArgs.builder()
            .data(DataArgs.builder()
                .innerData(InnerDataArgs.builder()
                    .boolean_(false)
                    .float_(2.17)
                    .integer(-12)
                    .string("Goodbye")
                    .boolArray(                    
                        false,
                        true)
                    .stringMap(Map.ofEntries(
                        Map.entry("two", "turtle doves"),
                        Map.entry("three", "french hens")
                    ))
                    .build())
                .boolean_(true)
                .float_(4.5)
                .integer(1024)
                .string("Hello")
                .boolArray(true)
                .stringMap(Map.ofEntries(
                    Map.entry("x", "100"),
                    Map.entry("y", "200")
                ))
                .innerDataList(InnerDataArgs.builder()
                    .boolean_(false)
                    .float_(3.14)
                    .integer(42)
                    .string("Partridge")
                    .boolArray(true)
                    .stringMap(Map.of("one", "in a pear tree"))
                    .build())
                .build())
            .build());

        ctx.export("bool", res.data().applyValue(_data -> _data.boolean_()));
        ctx.export("array", res.data().applyValue(_data -> _data.boolArray().get(0)));
        ctx.export("map", res.data().applyValue(_data -> _data.stringMap().get("x")));
        ctx.export("nested", res.data().applyValue(_data -> _data.innerData().stringMap().get("three")));
        ctx.export("listIndex", res.data().applyValue(_data -> _data.innerDataList().get(0).string()));
    }
}
