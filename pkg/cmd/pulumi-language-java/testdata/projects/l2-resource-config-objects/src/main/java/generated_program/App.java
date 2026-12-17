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
        final var plainNumberArray = config.requireObject("plainNumberArray", com.pulumi.core.TypeShape.list(Double.class));
        final var plainBooleanMap = config.requireObject("plainBooleanMap", com.pulumi.core.TypeShape.map(String.class, Boolean.class));
        final var secretNumberArray = config.requireSecretObject("secretNumberArray", com.pulumi.core.TypeShape.list(Double.class));
        final var secretBooleanMap = config.requireSecretObject("secretBooleanMap", com.pulumi.core.TypeShape.map(String.class, Boolean.class));
        var plain = new Resource("plain", ResourceArgs.builder()
            .boolean_(true)
            .float_(3.5)
            .integer(3)
            .string("plain")
            .numberArray(plainNumberArray)
            .booleanMap(plainBooleanMap)
            .build());

        var secret = new Resource("secret", ResourceArgs.builder()
            .boolean_(true)
            .float_(3.5)
            .integer(3)
            .string("secret")
            .numberArray(secretNumberArray)
            .booleanMap(secretBooleanMap)
            .build());

    }
}
