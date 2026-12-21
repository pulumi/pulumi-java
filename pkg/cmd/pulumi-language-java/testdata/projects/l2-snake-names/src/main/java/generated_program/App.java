package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.snake_names.cool_module.Some_resource;
import com.pulumi.snake_names.cool_module.Some_resourceArgs;
import com.pulumi.snake_names.cool_module.inputs.Nested_inputArgs;
import com.pulumi.snake_names.cool_module.Another_resource;
import com.pulumi.snake_names.cool_module.Another_resourceArgs;
import com.pulumi.snake_names.cool_module.Cool_moduleFunctions;
import com.pulumi.snake_names.cool_module.inputs.Some_dataArgs;
import com.pulumi.snake_names.cool_module.inputs.EntryArgs;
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
        // Resource inputs are correctly translated
        var first = new Some_resource("first", Some_resourceArgs.builder()
            .the_input(true)
            .nested(Nested_inputArgs.builder()
                .nested_value("nested")
                .build())
            .build());

        ctx.export("theOutput", first.the_output());
        // Datasource outputs are correctly translated
        var third = new Another_resource("third", Another_resourceArgs.builder()
            .the_input(Cool_moduleFunctions.some_data(Some_dataArgs.builder()
                .the_input(first.the_output().applyValue(_the_output -> _the_output.get("someKey").get(0).nested_output()))
                .nested(EntryArgs.builder()
                    .value("fuzz")
                    .build())
                .build()).applyValue(_invoke -> _invoke.nested_output().get(0).get("key").value()))
            .build());

    }
}
