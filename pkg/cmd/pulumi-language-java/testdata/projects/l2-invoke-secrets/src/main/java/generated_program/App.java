package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.simple.Resource;
import com.pulumi.simple.ResourceArgs;
import com.pulumi.simpleinvoke.SimpleinvokeFunctions;
import com.pulumi.simpleinvoke.inputs.SecretInvokeArgs;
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
        var res = new Resource("res", ResourceArgs.builder()
            .value(true)
            .build());

        ctx.export("nonSecret", SimpleinvokeFunctions.secretInvoke(SecretInvokeArgs.builder()
            .value("hello")
            .secretResponse(false)
            .build()).applyValue(_invoke -> _invoke.response()));
        ctx.export("firstSecret", SimpleinvokeFunctions.secretInvoke(SecretInvokeArgs.builder()
            .value("hello")
            .secretResponse(res.value())
            .build()).applyValue(_invoke -> _invoke.response()));
        ctx.export("secondSecret", SimpleinvokeFunctions.secretInvoke(SecretInvokeArgs.builder()
            .value(Output.ofSecret("goodbye"))
            .secretResponse(false)
            .build()).applyValue(_invoke -> _invoke.response()));
    }
}
