package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.output.ComplexResource;
import com.pulumi.output.ComplexResourceArgs;
import static com.pulumi.codegen.internal.Maps.entries;
import static com.pulumi.codegen.internal.Maps.lookup;
import static com.pulumi.codegen.internal.Maps.toMap;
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
        var res = new ComplexResource("res", ComplexResourceArgs.builder()
            .value(1.0)
            .build());

        ctx.export("entriesOutput", res.outputMap().applyValue(_outputMap -> entries(_outputMap)));
        ctx.export("lookupOutput", res.outputMap().applyValue(_outputMap -> lookup(_outputMap, "x", "default")));
        ctx.export("lookupOutputDefault", res.outputMap().applyValue(_outputMap -> lookup(_outputMap, "y", "default")));
        ctx.export("entriesObjectOutput", res.outputObject().applyValue(_outputObject -> entries(toMap(_outputObject))));
        ctx.export("lookupObjectOutput", res.outputObject().applyValue(_outputObject -> lookup(toMap(_outputObject), "output", "default")));
        ctx.export("lookupObjectOutputDefault", res.outputObject().applyValue(_outputObject -> lookup(toMap(_outputObject), "missing", "default")));
        ctx.export("lengthOutput", res.outputMap().applyValue(_outputMap -> _outputMap.size()));
        ctx.export("lengthObjectOutput", res.outputObject().applyValue(_outputObject -> toMap(_outputObject).size()));
    }
}
