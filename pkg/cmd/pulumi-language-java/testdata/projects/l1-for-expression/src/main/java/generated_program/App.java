package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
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
        final var names = Arrays.asList(        
            "alpha",
            "beta",
            "gamma");

        final var tags = Map.ofEntries(
            Map.entry("Environment", "production"),
            Map.entry("Team", "infra")
        );

        ctx.export("prefixed", names.stream().map(n -> String.format("prefix-%s", n)).collect(Collectors.toList()));
        ctx.export("filtered", names.stream().filter(n -> n != "beta").map(n -> n).collect(Collectors.toList()));
        ctx.export("indexed", IntStream.range(0, names.size()).boxed().map(i -> String.format("%s:%s", i, names.get(i))).collect(Collectors.toList()));
        ctx.export("tagList", tags.entrySet().stream().sorted(Map.Entry.comparingByKey()).map(entry -> String.format("%s=%s", entry.getKey(), entry.getValue())).collect(Collectors.toList()));
        ctx.export("prefixedMap", names.stream().collect(Collectors.toMap(n -> n, n -> String.format("prefix-%s", n))));
        ctx.export("filteredTags", tags.entrySet().stream().sorted(Map.Entry.comparingByKey()).filter(entry -> !entry.getKey().equals("Team")).collect(Collectors.toMap(entry -> entry.getKey(), entry -> entry.getValue())));
    }
}
