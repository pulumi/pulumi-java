package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.primitivedefaults.Resource;
import com.pulumi.primitivedefaults.ResourceArgs;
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
        var resExplicit = new Resource("resExplicit", ResourceArgs.builder()
            .boolean_(true)
            .float_(3.14)
            .integer(42)
            .string("hello")
            .build());

        var resDefaulted = new Resource("resDefaulted", ResourceArgs.builder().build());

    }
}
