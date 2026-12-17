package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.nestedobject.Target;
import com.pulumi.nestedobject.TargetArgs;
import com.pulumi.codegen.internal.KeyedValue;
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
        final var config = ctx.config();
        final var itemMap = config.requireObject("itemMap", com.pulumi.core.TypeShape.map(String.class, String.class));
        final var mapResource = new java.util.HashMap<String, Target>();
        for (var range : KeyedValue.of(itemMap)) {
            mapResource.put(range.key(), new Target("mapResource-" + range.key(), TargetArgs.builder()
                .name(String.format("%s=%s", range.key(), range.value()))
                .build()));
        }

        var mapTarget = new Target("mapTarget", TargetArgs.builder()
            .name(mapResource.get("k1").name().applyValue(_name -> String.format("%s+", _name)))
            .build());

    }
}
