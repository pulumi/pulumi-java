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
        final var config = ctx.config();
        final var anObject = config.requireObject("anObject", AnObjectConfig.class);
        final var anyObject = config.requireObject("anyObject", com.pulumi.core.TypeShape.map(String.class, Object.class));
        final var l = Output.ofSecret(Arrays.asList(1));

        final var m = Output.ofSecret(Map.of("key", true));

        final var c = Output.ofSecret(anObject);

        final var o = Output.ofSecret(Map.of("property", "value"));

        final var a = Output.ofSecret(anyObject);

        ctx.export("l", l.applyValue(_l -> _l.get(0)));
        ctx.export("m", m.applyValue(_m -> _m.get("key")));
        ctx.export("c", c.applyValue(_c -> _c.property()));
        ctx.export("o", o.applyValue(_o -> _o.get("property")));
        ctx.export("a", a.applyValue(_a -> _a.get("property")));
    }

    public static class AnObjectConfig {
        private String property;
        public String property() { return property; }
    }
}
