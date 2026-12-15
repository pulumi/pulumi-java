package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import static com.pulumi.codegen.internal.Maps.entries;
import static com.pulumi.codegen.internal.Maps.lookup;
import java.util.stream.Collectors;
import java.util.stream.IntStream;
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
        final var aMap = config.requireObject("aMap", com.pulumi.core.TypeShape.map(String.class, String.class));
        ctx.export("entriesOutput", entries(aMap));
        ctx.export("lookupOutput", lookup(aMap, "keyPresent", "default"));
        ctx.export("lookupOutputDefault", lookup(aMap, "keyMissing", "default"));
        ctx.export("lookupLiteral", lookup(Map.ofEntries(
            Map.entry("a", 1),
            Map.entry("b", 2)
        ), "c", 3));
        ctx.export("lookupLiteralMismatchedType", lookup(Map.ofEntries(
            Map.entry("a", 1),
            Map.entry("b", 2)
        ), "c", true));
        ctx.export("deprecatedTwoArgumentLookup", Map.ofEntries(
            Map.entry("a", 1),
            Map.entry("b", 2)
        ).get("a"));
        final var alternativeNames = config.getObject("alternativeNames", com.pulumi.core.TypeShape.map(String.class, Object.class)).orElse(Map.ofEntries(
        ));
        ctx.export("names", entries(alternativeNames).stream().map(entry -> entry.get("value")).collect(Collectors.toList()));
        ctx.export("lengthOutput", aMap.size());
        ctx.export("lengthDynamicOutput", alternativeNames.size());
    }
}
