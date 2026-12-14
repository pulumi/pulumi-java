package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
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
        final var a = config.requireDouble("a");
        final var b = config.requireDouble("b");
        final var c = config.requireInteger("c");
        final var d = config.requireInteger("d");
        ctx.export("maxResult", Math.max(a, b));
        ctx.export("minResult", Math.min(a, b));
        ctx.export("intMaxResult", Math.max(c, d));
        ctx.export("intMinResult", Math.min(c, d));
    }
}
