package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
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
        ctx.export("sumTimes", (1 + 2) * 3);
        ctx.export("minusMinus", 10 - (4 - 3));
        ctx.export("notAnd", !(true && false));
        ctx.export("negateSum", -(1 + 2));
        ctx.export("conditionalIndex", (true ? Arrays.asList(1) : Arrays.asList(2)).get(0));
        ctx.export("conditionalCondition", (true ? false : true) ? "yes" : "no");
    }
}
