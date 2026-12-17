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
        final var createBool = config.requireBoolean("createBool");
        var boolResource = createBool ? new Target("boolResource", TargetArgs.builder()
            .name("bool-resource")
            .build()) : null;

        var boolTarget = new Target("boolTarget", TargetArgs.builder()
            .name(boolResource.name().applyValue(_name -> String.format("%s+", _name)))
            .build());

    }
}
