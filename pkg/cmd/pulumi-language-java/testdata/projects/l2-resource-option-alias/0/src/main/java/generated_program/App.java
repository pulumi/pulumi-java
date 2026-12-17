package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.simple.Resource;
import com.pulumi.simple.ResourceArgs;
import com.pulumi.component.Custom;
import com.pulumi.component.CustomArgs;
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
        // Make a simple resource to use as a parent
        var parent = new Resource("parent", ResourceArgs.builder()
            .value(true)
            .build());

        var aliasURN = new Resource("aliasURN", ResourceArgs.builder()
            .value(true)
            .build());

        var aliasName = new Resource("aliasName", ResourceArgs.builder()
            .value(true)
            .build());

        var aliasNoParent = new Resource("aliasNoParent", ResourceArgs.builder()
            .value(true)
            .build());

        var aliasParent = new Resource("aliasParent", ResourceArgs.builder()
            .value(true)
            .build(), CustomResourceOptions.builder()
                .parent(aliasURN)
                .build());

        var aliasType = new Custom("aliasType", CustomArgs.builder()
            .value("true")
            .build());

    }
}
