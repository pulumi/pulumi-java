package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.reservednames.ElementType;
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
        // A resource whose `elementType` property collides with the `ElementType()` method that
        // generated Go SDK types must implement.
        var elem = new ElementType("elem", com.pulumi.reservednames.ElementTypeArgs.builder()
            .elementType(com.pulumi.reservednames.inputs.ElementTypeArgs.builder()
                .elementType("nested")
                .build())
            .build());

        ctx.export("elementType", elem.elementType());
        ctx.export("nested", elem.elementType().applyValue(_elementType -> _elementType.elementType()));
    }
}
