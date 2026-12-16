package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.subpackage.SubpackageFunctions;
import com.pulumi.subpackage.inputs.DoHelloWorldArgs;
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
        ctx.export("parameterValue", SubpackageFunctions.doHelloWorld(DoHelloWorldArgs.builder()
            .input("goodbye")
            .build()).applyValue(_invoke -> _invoke.output()));
    }
}
