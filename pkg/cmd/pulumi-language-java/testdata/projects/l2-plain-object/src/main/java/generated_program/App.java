package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.plainobject.Resource;
import com.pulumi.plainobject.ResourceArgs;
import com.pulumi.plainobject.inputs.DataArgs;
import com.pulumi.plainobject.inputs.InnerArgs;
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
            .nonPlainData(DataArgs.builder()
                .optional(InnerArgs.builder()
                    .value("non-plain optional")
                    .build())
                .required(InnerArgs.builder()
                    .value("non-plain required")
                    .build())
                .build())
            .optionalData(DataArgs.builder()
                .optional(InnerArgs.builder()
                    .value("optional optional")
                    .build())
                .required(InnerArgs.builder()
                    .value("optional required")
                    .build())
                .build())
            .requiredData(DataArgs.builder()
                .optional(InnerArgs.builder()
                    .value("required optional")
                    .build())
                .required(InnerArgs.builder()
                    .value("required required")
                    .build())
                .build())
            .dataList(DataArgs.builder()
                .optional(InnerArgs.builder()
                    .value("list optional")
                    .build())
                .required(InnerArgs.builder()
                    .value("list required")
                    .build())
                .build())
            .dataMap(Map.of("key", DataArgs.builder()
                .optional(InnerArgs.builder()
                    .value("map optional")
                    .build())
                .required(InnerArgs.builder()
                    .value("map required")
                    .build())
                .build()))
            .build());

    }
}
