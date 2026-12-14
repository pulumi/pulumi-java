package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.resources.Stash;
import com.pulumi.resources.StashArgs;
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
        // Test that "pkg:typ" type tokens are accepted in PCL and are correctly expanded out. We also have an L2 test around
        // this but it's worth checking with the pulumi schema as it would be too easy for codegen to special case it differently.
        var myStash = new Stash("myStash", StashArgs.builder()
            .input("test")
            .build());

        ctx.export("stashInput", myStash.input());
        ctx.export("stashOutput", myStash.output());
    }
}
