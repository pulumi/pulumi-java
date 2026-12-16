package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.nestedobject.Container;
import com.pulumi.nestedobject.ContainerArgs;
import com.pulumi.nestedobject.Receiver;
import com.pulumi.nestedobject.ReceiverArgs;
import com.pulumi.nestedobject.MapContainer;
import com.pulumi.nestedobject.MapContainerArgs;
import java.util.stream.Collectors;
import java.util.stream.IntStream;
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
                "b",
                "c")
            .build());

        // for over list<object> output
        var receiver = new Receiver("receiver", ReceiverArgs.builder()
            .details(source.details().applyValue(_details -> IntStream.range(0, _details.size()).boxed().map(__ -> com.pulumi.nestedobject.inputs.DetailArgs.builder()
                .key(_details.get(__).key())
                .value(_details.get(__).value())
                .build()).collect(Collectors.toList())))
            .build());

        // for over list<string> output
        var fromSimple = new Container("fromSimple", ContainerArgs.builder()
            .inputs(source.details().applyValue(_details -> IntStream.range(0, _details.size()).boxed().map(__ -> _details.get(__).value()).collect(Collectors.toList())))
            .build());

        // for producing a map
        var mapped = new MapContainer("mapped", MapContainerArgs.builder()
            .tags(source.details().applyValue(_details -> IntStream.range(0, _details.size()).boxed().collect(Collectors.toMap(__ -> _details.get(__).key(), __ -> _details.get(__).value()))))
            .build());

    }
}
