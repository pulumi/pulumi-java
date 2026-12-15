package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import static com.pulumi.codegen.internal.Serialization.*;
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
        final var aString = config.require("aString");
        final var aNumber = config.requireDouble("aNumber");
        final var aList = config.requireObject("aList", com.pulumi.core.TypeShape.list(String.class));
        final var aSecret = config.requireSecret("aSecret");
        ctx.export("stringOutput", serializeJson(
            aString));
        ctx.export("numberOutput", serializeJson(
            aNumber));
        ctx.export("boolOutput", serializeJson(
            true));
        ctx.export("arrayOutput", serializeJson(
            jsonArray(
                "x", 
                "y", 
                "z"
            )));
        ctx.export("objectOutput", serializeJson(
            jsonObject(
                jsonProperty("key", "value"),
                jsonProperty("count", 1)
            )));
        // Nested object using config values
        final var nestedObject = Map.ofEntries(
            Map.entry("anObject", Map.ofEntries(
                Map.entry("name", aString),
                Map.entry("items", aList)
            )),
            Map.entry("a_secret", aSecret)
        );

        ctx.export("nestedOutput", serializeJsonAwaitingOutputs(
            nestedObject));
    }
}
