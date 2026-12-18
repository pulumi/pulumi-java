package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.primitive.Resource;
import com.pulumi.primitive.ResourceArgs;
import com.pulumi.primitive.PrimitiveFunctions;
import com.pulumi.primitive.inputs.InvokeArgs;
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
            .boolean_(false)
            .float_(2.17)
            .integer(-12)
            .string("adversarial")
            .numberArray(            
                0.0,
                1.0)
            .booleanMap(Map.ofEntries(
                Map.entry("__type", true),
                Map.entry("__internal", false),
                Map.entry("__provider", true),
                Map.entry("__version", false),
                Map.entry("", true),
                Map.entry("Some ${common} \"characters\" 'that' need escaping: \\ (backslash), \t (tab), \033 (escape), \007 (bell), \000 (null), \udb40\udc21 (tag space)", false),
                Map.entry("Format and glob specifiers: %percent ...ellipsis {open }close *asterisk ?question ,comma &&and ||or !not =>arrow ==equal :colon /slash", true)
            ))
            .build());

        final var invokeResult = PrimitiveFunctions.invoke(InvokeArgs.builder()
            .boolean_(false)
            .float_(2.17)
            .integer(-12)
            .string("adversarial")
            .numberArray(            
                0.0,
                1.0)
            .booleanMap(Map.ofEntries(
                Map.entry("__type", true),
                Map.entry("__internal", false),
                Map.entry("__provider", true),
                Map.entry("__version", false),
                Map.entry("", true),
                Map.entry("Some ${common} \"characters\" 'that' need escaping: \\ (backslash), \t (tab), \033 (escape), \007 (bell), \000 (null), \udb40\udc21 (tag space)", false),
                Map.entry("Format and glob specifiers: %percent ...ellipsis {open }close *asterisk ?question ,comma &&and ||or !not =>arrow ==equal :colon /slash", true)
            ))
            .build());

        ctx.export("resourceBooleanMap", res.booleanMap());
        ctx.export("invokeBooleanMap", invokeResult.applyValue(_invokeResult -> _invokeResult.booleanMap()));
    }
}
