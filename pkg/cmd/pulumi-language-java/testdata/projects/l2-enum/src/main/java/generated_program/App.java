package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.enum_.Deluxe;
import com.pulumi.enum_.DeluxeArgs;
import com.pulumi.enum_.inputs.HolderArgs;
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
        var sink1 = new com.pulumi.enum_.Res("sink1", com.pulumi.enum_.ResArgs.builder()
            .intEnum(com.pulumi.enum_.enums.IntEnum.IntOne)
            .stringEnum(com.pulumi.enum_.enums.StringEnum.StringTwo)
            .build());

        var sink2 = new com.pulumi.enum_.mod.Res("sink2", com.pulumi.enum_.mod.ResArgs.builder()
            .intEnum(com.pulumi.enum_.mod.enums.IntEnum.IntOne)
            .stringEnum(com.pulumi.enum_.mod.enums.StringEnum.StringTwo)
            .build());

        var sink3 = new com.pulumi.enum_.mod_nested.Res("sink3", com.pulumi.enum_.mod_nested.ResArgs.builder()
            .intEnum(com.pulumi.enum_.mod_nested.enums.IntEnum.IntOne)
            .stringEnum(com.pulumi.enum_.mod_nested.enums.StringEnum.StringTwo)
            .build());

        var sink4 = new Deluxe("sink4", DeluxeArgs.builder()
            .numberEnum(com.pulumi.enum_.enums.NumberEnum.ZeroPointOne)
            .wordyEnum(com.pulumi.enum_.enums.WordyEnum.It_s_got_apostrophes)
            .arrayOfEnum(            
                com.pulumi.enum_.enums.StringEnum.StringOne,
                com.pulumi.enum_.enums.StringEnum.StringTwo)
            .mapOfEnum(Map.ofEntries(
                Map.entry("small", com.pulumi.enum_.enums.IntEnum.IntOne),
                Map.entry("large", com.pulumi.enum_.enums.IntEnum.IntTwo)
            ))
            .holder(HolderArgs.builder()
                .size(com.pulumi.enum_.enums.IntEnum.IntTwo)
                .color(com.pulumi.enum_.enums.StringEnum.StringOne)
                .build())
            .unionEnum(com.pulumi.enum_.enums.WordyEnum.A_Value_With_Spaces_)
            .build());

    }
}
