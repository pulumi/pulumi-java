package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.component.ComponentCustomRefOutput;
import com.pulumi.component.ComponentCustomRefOutputArgs;
import com.pulumi.component.ComponentCustomRefInputOutput;
import com.pulumi.component.ComponentCustomRefInputOutputArgs;
import com.pulumi.component.Custom;
import com.pulumi.component.CustomArgs;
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
        var component1 = new ComponentCustomRefOutput("component1", ComponentCustomRefOutputArgs.builder()
            .value("foo-bar-baz")
            .build());

        var component2 = new ComponentCustomRefInputOutput("component2", ComponentCustomRefInputOutputArgs.builder()
            .inputRef(component1.ref())
            .build());

        var custom1 = new Custom("custom1", CustomArgs.builder()
            .value(component2.inputRef().apply(_inputRef -> _inputRef.value()))
            .build());

        var custom2 = new Custom("custom2", CustomArgs.builder()
            .value(component2.outputRef().apply(_outputRef -> _outputRef.value()))
            .build());

    }
}
