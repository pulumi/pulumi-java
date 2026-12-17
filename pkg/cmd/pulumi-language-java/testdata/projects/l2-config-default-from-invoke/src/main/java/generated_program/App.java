package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.simpleinvoke.SimpleinvokeFunctions;
import com.pulumi.simpleinvoke.inputs.MyInvokeArgs;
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
        final var myInvokeResult = SimpleinvokeFunctions.myInvoke(MyInvokeArgs.builder()
            .value("hello")
            .build());

        final var defaultFromInvoke = config.get("defaultFromInvoke").map(Output::of).orElse(myInvokeResult.applyValue(_myInvokeResult -> _myInvokeResult.result()));
        ctx.export("result", defaultFromInvoke);
    }
}
