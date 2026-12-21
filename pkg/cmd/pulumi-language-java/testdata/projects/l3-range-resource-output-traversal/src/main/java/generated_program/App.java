package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.nestedobject.Container;
import com.pulumi.nestedobject.ContainerArgs;
import com.pulumi.nestedobject.MapContainer;
import com.pulumi.nestedobject.MapContainerArgs;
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
        var container = new Container("container", ContainerArgs.builder()
            .inputs(            
                "alpha",
                "bravo")
            .build());

        var mapContainer = new MapContainer("mapContainer", MapContainerArgs.builder()
            .tags(Map.ofEntries(
                Map.entry("k1", "charlie"),
                Map.entry("k2", "delta")
            ))
            .build());

        // A resource that ranges over a computed list
        final var listOutput = container.details().applyValue(rangeBody -> {
            final var resources = new ArrayList<Target>();
            for (var range : KeyedValue.of(rangeBody)) {
                resources.add(new Target("listOutput-" + range.key(), TargetArgs.builder()
                    .name(range.value().value())
                    .build()));
            }
            return resources;
        });

        // A resource that ranges over a computed map
        final var mapOutput = mapContainer.tags().applyValue(rangeBody -> {
            final var resources = new java.util.HashMap<String, Target>();
            for (var range : KeyedValue.of(rangeBody)) {
                resources.put(range.key(), new Target("mapOutput-" + range.key(), TargetArgs.builder()
                    .name(String.format("%s=>%s", range.key(), range.value()))
                    .build()));
            }
            return resources;
        });

    }
}
