package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.constant.Resource;
import com.pulumi.constant.ResourceArgs;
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
        var first = new Resource("first");

        ctx.export("kind", first.kind().applyValue(_v -> _v.orElse(null)));
        ctx.export("flag", first.flag().applyValue(_v -> _v.orElse(null)));
        ctx.export("count", first.count().applyValue(_v -> _v.orElse(null)));
        ctx.export("ratio", first.ratio().applyValue(_v -> _v.orElse(null)));
    }
}
