package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.primitive.Resource;
import com.pulumi.primitive.ResourceArgs;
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
        final var plainBool = config.requireBoolean("plainBool");
        final var plainNumber = config.requireDouble("plainNumber");
        final var plainInteger = config.requireInteger("plainInteger");
        final var plainString = config.require("plainString");
        final var secretBool = config.requireSecretBoolean("secretBool");
        final var secretNumber = config.requireSecretDouble("secretNumber");
        final var secretInteger = config.requireSecretInteger("secretInteger");
        final var secretString = config.requireSecret("secretString");
        var plain = new Resource("plain", ResourceArgs.builder()
            .boolean_(plainBool)
            .float_(plainNumber)
            .integer(plainInteger)
            .string(plainString)
            .numberArray(            
                -1.0,
                0.0,
                1.0)
            .booleanMap(Map.ofEntries(
                Map.entry("t", true),
                Map.entry("f", false)
            ))
            .build());

        var secret = new Resource("secret", ResourceArgs.builder()
            .boolean_(secretBool)
            .float_(secretNumber)
            .integer(secretInteger)
            .string(secretString)
            .numberArray(            
                -2.0,
                0.0,
                2.0)
            .booleanMap(Map.ofEntries(
                Map.entry("t", true),
                Map.entry("f", false)
            ))
            .build());

    }
}
