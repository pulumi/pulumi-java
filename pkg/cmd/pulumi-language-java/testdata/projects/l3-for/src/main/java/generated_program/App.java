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
        final var config = ctx.config();
        final var names = config.requireObject("names", com.pulumi.core.TypeShape.list(String.class));
        final var tags = config.requireObject("tags", com.pulumi.core.TypeShape.map(String.class, String.class));
        ctx.export("greetings", IntStream.range(0, names.size()).boxed().map(__ -> String.format("Hello, %s!", names.get(__))).collect(Collectors.toList()));
        ctx.export("numbered", IntStream.range(0, names.size()).boxed().map(i -> String.format("%s-%s", i, names.get(i))).collect(Collectors.toList()));
        ctx.export("tagList", tags.entrySet().stream().sorted(Map.Entry.comparingByKey()).map(entry -> String.format("%s=%s", entry.getKey(), entry.getValue())).collect(Collectors.toList()));
        ctx.export("greetingMap", IntStream.range(0, names.size()).boxed().collect(Collectors.toMap(__ -> names.get(__), __ -> String.format("Hello, %s!", names.get(__)))));
        ctx.export("filteredList", IntStream.range(0, names.size()).boxed().filter(__ -> !names.get(__).equals("b")).map(__ -> names.get(__)).collect(Collectors.toList()));
        ctx.export("filteredMap", IntStream.range(0, names.size()).boxed().filter(__ -> !names.get(__).equals("b")).collect(Collectors.toMap(__ -> names.get(__), __ -> String.format("Hello, %s!", names.get(__)))));
    }
}
