package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.arrayorany.ObjectList;
import com.pulumi.arrayorany.ObjectListArgs;
import com.pulumi.arrayorany.inputs.ItemArgs;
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
        var objectList = new ObjectList("objectList", ObjectListArgs.builder()
            .values(Arrays.asList(            
                ItemArgs.builder()
                    .itemName("first")
                    .build(),
                ItemArgs.builder()
                    .itemName("second")
                    .build()))
            .build());

        var objectAny = new ObjectList("objectAny", ObjectListArgs.builder()
            .values(Map.of("any", true))
            .build());

    }
}
