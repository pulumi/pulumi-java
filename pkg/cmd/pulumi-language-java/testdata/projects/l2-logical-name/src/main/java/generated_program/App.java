package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.simple.Resource;
import com.pulumi.simple.ResourceArgs;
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
        final var configLexicalName = config.requireBoolean("cC-Charlie_charlie.\ud83d\ude03\u2049\ufe0f");
        var resourceLexicalName = new Resource("aA-Alpha_alpha.\ud83e\udd2f\u2049\ufe0f", ResourceArgs.builder()
            .value(configLexicalName)
            .build());

        ctx.export("bB-Beta_beta.\ud83d\udc9c\u2049", resourceLexicalName.value());
        ctx.export("dD-Delta_delta.\ud83d\udd25\u2049", resourceLexicalName.value());
    }
}
