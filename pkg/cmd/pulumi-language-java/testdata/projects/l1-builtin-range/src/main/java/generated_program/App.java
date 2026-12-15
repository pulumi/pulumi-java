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
        final var from = config.requireInteger("from");
        final var to = config.requireInteger("to");
        ctx.export("rangeTo", IntStream.range(0, to).boxed().collect(Collectors.toList()));
        ctx.export("rangeFromTo", IntStream.range(from, to).boxed().collect(Collectors.toList()));
        ctx.export("literalTo", IntStream.range(0, 3).boxed().collect(Collectors.toList()));
        ctx.export("literalFromTo", IntStream.range(2, 5).boxed().collect(Collectors.toList()));
        ctx.export("literalEmpty", IntStream.range(3, 3).boxed().collect(Collectors.toList()));
    }
}
