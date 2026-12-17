package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.outputonlyinvoke.OutputonlyinvokeFunctions;
import com.pulumi.outputonlyinvoke.inputs.MyInvokeArgs;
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
        ctx.export("hello", OutputonlyinvokeFunctions.myInvoke(MyInvokeArgs.builder()
            .value("hello")
            .build()).applyValue(_invoke -> _invoke.result()));
        ctx.export("goodbye", OutputonlyinvokeFunctions.myInvoke(MyInvokeArgs.builder()
            .value("goodbye")
            .build()).applyValue(_invoke -> _invoke.result()));
    }
}
