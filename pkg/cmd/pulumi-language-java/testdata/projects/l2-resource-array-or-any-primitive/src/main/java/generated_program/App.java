package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.arrayorany.StringList;
import com.pulumi.arrayorany.StringListArgs;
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
        var stringList = new StringList("stringList", StringListArgs.builder()
            .values(Arrays.asList(            
                "a",
                "b",
                "c"))
            .build());

        var stringAny = new StringList("stringAny", StringListArgs.builder()
            .values(Map.of("any", true))
            .build());

    }
}
