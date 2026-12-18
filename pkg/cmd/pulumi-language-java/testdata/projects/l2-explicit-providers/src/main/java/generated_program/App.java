package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.component.Provider;
import com.pulumi.component.ComponentCallable;
import com.pulumi.component.ComponentCallableArgs;
import com.pulumi.resources.ComponentResourceOptions;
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
        var explicit = new Provider("explicit");

        var list = new ComponentCallable("list", ComponentCallableArgs.builder()
            .value("value")
            .build(), ComponentResourceOptions.builder()
                .providers(explicit)
                .build());

        var map = new ComponentCallable("map", ComponentCallableArgs.builder()
            .value("value")
            .build(), ComponentResourceOptions.builder()
                .providers(explicit)
                .build());

    }
}
