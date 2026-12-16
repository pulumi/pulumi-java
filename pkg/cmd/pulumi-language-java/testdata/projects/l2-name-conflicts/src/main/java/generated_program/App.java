package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.names.mod.Res;
import com.pulumi.names.mod.ResArgs;
import com.pulumi.moduleformat.mod.Resource;
import com.pulumi.moduleformat.mod.ResourceArgs;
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
        final var names = config.getBoolean("names").orElse(true);
        final var Names = config.getBoolean("Names").orElse(true);
        final var mod = config.get("mod").orElse("module");
        final var Mod = config.get("Mod").orElse("format");
        var namesResource = new Res("namesResource", ResArgs.builder()
            .value(names)
            .build());

        var modResource = new Resource("modResource", ResourceArgs.builder()
            .text(String.format("%s-%s", mod, Mod))
            .build());

        ctx.export("namesResourceVal", namesResource.value());
        ctx.export("modResourceText", modResource.text());
        ctx.export("nameVariables", names && Names);
        ctx.export("modVariables", String.format("%s-%s", mod, Mod));
    }
}
