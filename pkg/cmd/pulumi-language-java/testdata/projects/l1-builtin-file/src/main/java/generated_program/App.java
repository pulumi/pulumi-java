package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import static com.pulumi.codegen.internal.Files.fileBase64;
import static com.pulumi.codegen.internal.Files.fileBase64Sha256;
import static com.pulumi.codegen.internal.Files.readFile;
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
        final var fileContent = readFile("testfile.txt");

        final var fileB64 = fileBase64("testfile.txt");

        final var fileSha = fileBase64Sha256("testfile.txt");

        ctx.export("fileContent", fileContent);
        ctx.export("fileB64", fileB64);
        ctx.export("fileSha", fileSha);
    }
}
