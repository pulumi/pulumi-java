package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import static com.pulumi.codegen.internal.Lists.singleOrNone;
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
        final var aList = config.requireObject("aList", com.pulumi.core.TypeShape.list(String.class));
        final var singleOrNoneList = config.requireObject("singleOrNoneList", com.pulumi.core.TypeShape.list(String.class));
        final var aString = config.require("aString");
        ctx.export("elementOutput1", aList.get(1));
        ctx.export("elementOutput2", aList.get(2));
        ctx.export("joinOutput", String.join("|", aList));
        ctx.export("lengthOutput", aList.size());
        ctx.export("splitOutput", Arrays.asList(aString.split("-")));
        ctx.export("singleOrNoneOutput", Arrays.asList(singleOrNone(singleOrNoneList)));
    }
}
