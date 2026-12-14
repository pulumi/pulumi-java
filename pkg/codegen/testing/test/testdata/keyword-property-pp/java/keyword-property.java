package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.keywordprop.Cluster;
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
        var cluster = new Cluster("cluster");

        ctx.export("kubeconfig", cluster.kubeconfigs().applyValue(_kubeconfigs -> _kubeconfigs.default_()));
        ctx.export("clusterId", cluster.id());
    }
}
