package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.simple.Resource;
import com.pulumi.simple.ResourceArgs;
import com.pulumi.resources.CustomResourceOptions;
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
        var withDefaultURL = new Resource("withDefaultURL", ResourceArgs.builder()
            .value(true)
            .build());

        var withExplicitDefaultURL = new Resource("withExplicitDefaultURL", ResourceArgs.builder()
            .value(true)
            .build());

        var withCustomURL1 = new Resource("withCustomURL1", ResourceArgs.builder()
            .value(true)
            .build(), CustomResourceOptions.builder()
                .pluginDownloadURL("https://custom.pulumi.test/provider1")
                .build());

        var withCustomURL2 = new Resource("withCustomURL2", ResourceArgs.builder()
            .value(false)
            .build(), CustomResourceOptions.builder()
                .pluginDownloadURL("https://custom.pulumi.test/provider2")
                .build());

    }
}
