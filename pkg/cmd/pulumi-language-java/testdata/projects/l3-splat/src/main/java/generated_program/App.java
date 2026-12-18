package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.nestedobject.Container;
import com.pulumi.nestedobject.ContainerArgs;
import com.pulumi.optionalprimitiveref.Resource;
import com.pulumi.optionalprimitiveref.ResourceArgs;
import com.pulumi.optionalprimitiveref.inputs.DataArgs;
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

        var setOptional = new Resource("setOptional", ResourceArgs.builder()
            .data(DataArgs.builder()
                .build())
            .optionalData(DataArgs.builder()
                .string("set")
                .build())
            .build());

        var unsetOptional = new Resource("unsetOptional", ResourceArgs.builder()
            .data(DataArgs.builder()
                .build())
            .build());

        ctx.export("setOptionalSplat", setOptional.optionalData().applyValue(_v -> _v.orElse(null)).applyValue(_optionalData -> java.util.Optional.ofNullable(_optionalData).stream().map(element -> element.string()).collect(Collectors.toList())));
        ctx.export("unsetOptionalSplat", unsetOptional.optionalData().applyValue(_v -> _v.orElse(null)).applyValue(_optionalData -> java.util.Optional.ofNullable(_optionalData).stream().map(element -> element.string()).collect(Collectors.toList())));
        var list = new Resource("list", ResourceArgs.builder()
            .data(DataArgs.builder()
                .build())
            .dataList(            
                DataArgs.builder()
                    .string("set")
                    .build(),
                DataArgs.builder()
                    .build())
            .build());

        ctx.export("listSplat", list.dataList().applyValue(_v -> _v.orElse(null)).applyValue(_dataList -> java.util.Optional.ofNullable(_dataList).orElse(Arrays.asList()).stream().map(element -> element.string()).collect(Collectors.toList())));
        var emptyList = new Resource("emptyList", ResourceArgs.builder()
            .data(DataArgs.builder()
                .build())
            .dataList()
            .build());

        ctx.export("emptyListSplat", emptyList.dataList().applyValue(_v -> _v.orElse(null)).applyValue(_dataList -> java.util.Optional.ofNullable(_dataList).orElse(Arrays.asList()).stream().map(element -> element.string()).collect(Collectors.toList())));
    }
}
