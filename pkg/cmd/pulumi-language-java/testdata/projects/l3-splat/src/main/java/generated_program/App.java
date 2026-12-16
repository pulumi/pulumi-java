package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.nestedobject.Container;
import com.pulumi.nestedobject.ContainerArgs;
import java.util.stream.Collectors;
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
        var source = new Container("source", ContainerArgs.builder()
            .inputs(            
                "a",
                "b")
            .build());

        var sink = new Container("sink", ContainerArgs.builder()
            .inputs(source.details().applyValue(_details -> _details.stream().map(element -> element.value()).collect(Collectors.toList())))
            .build());

    }
}
