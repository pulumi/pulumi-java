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
        final var numItems = config.requireInteger("numItems");
        final var itemList = config.requireObject("itemList", com.pulumi.core.TypeShape.list(String.class));
        final var numResource = new ArrayList<Target>();
        for (var i = 0; i < numItems; i++) {
            numResource.add(new Target("numResource-" + i, TargetArgs.builder()
                .name(String.format("num-%s", i))
                .build()));

        
}
        var numTarget = new Target("numTarget", TargetArgs.builder()
            .name(numResource.get(0).name().applyValue(_name -> String.format("%s+", _name)))
            .build());

        final var listResource = new ArrayList<Target>();
        for (var range : KeyedValue.of(itemList)) {
            listResource.add(new Target("listResource-" + range.key(), TargetArgs.builder()
                .name(String.format("%s:%s", range.key(), range.value()))
                .build()));
        }

        var listTarget = new Target("listTarget", TargetArgs.builder()
            .name(listResource.get(1).name().applyValue(_name -> String.format("%s+", _name)))
            .build());

        final var listDynTarget = new ArrayList<Target>();
        for (var range : KeyedValue.of(itemList)) {
            listDynTarget.add(new Target("listDynTarget-" + range.key(), TargetArgs.builder()
                .name(listResource.get(Integer.parseInt(range.key())).name().applyValue(_name -> String.format("%s!", _name)))
                .build()));
        }

    }
}
