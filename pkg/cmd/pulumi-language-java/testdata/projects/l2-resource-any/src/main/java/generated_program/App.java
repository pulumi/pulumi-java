package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.anyhandled.Resource;
import com.pulumi.anyhandled.ResourceArgs;
import com.pulumi.asset.StringAsset;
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
        var aString = new Resource("aString", ResourceArgs.builder()
            .value("a string")
            .build());

        var aBoolean = new Resource("aBoolean", ResourceArgs.builder()
            .value(true)
            .build());

        var aNumber = new Resource("aNumber", ResourceArgs.builder()
            .value(42)
            .build());

        var aList = new Resource("aList", ResourceArgs.builder()
            .value(Arrays.asList(            
                1,
                true,
                "three"))
            .build());

        var anObject = new Resource("anObject", ResourceArgs.builder()
            .value(Map.ofEntries(
                Map.entry("key", "value"),
                Map.entry("nested", Map.of("count", 1))
            ))
            .build());

        var anAsset = new Resource("anAsset", ResourceArgs.builder()
            .value(new StringAsset("the asset contents"))
            .build());

    }
}
