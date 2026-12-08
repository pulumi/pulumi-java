package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.output.Provider;
import com.pulumi.output.ProviderArgs;
import com.pulumi.output.ComplexResource;
import com.pulumi.output.ComplexResourceArgs;
import com.pulumi.resources.CustomResourceOptions;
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
        // This test checks that when a provider doesn't return properties for fields it considers unknown the runtime
        // can still access that field as an output.
        var prov = new Provider("prov", ProviderArgs.builder()
            .elideUnknowns(true)
            .build());

        var unknown = new com.pulumi.output.Resource("unknown", com.pulumi.output.ResourceArgs.builder()
            .value(1.0)
            .build(), CustomResourceOptions.builder()
                .provider(prov)
                .build());

        var complex = new ComplexResource("complex", ComplexResourceArgs.builder()
            .value(1.0)
            .build(), CustomResourceOptions.builder()
                .provider(prov)
                .build());

        // Try and use the unknown output as an input to another resource to check that it doesn't cause any issues.
        var res = new com.pulumi.simple.Resource("res", com.pulumi.simple.ResourceArgs.builder()
            .value(unknown.output().applyValue(_output -> java.util.Objects.equals(_output, "hello")))
            .build());

        var resArray = new com.pulumi.simple.Resource("resArray", com.pulumi.simple.ResourceArgs.builder()
            .value(complex.outputArray().applyValue(_outputArray -> java.util.Objects.equals(_outputArray.get(0), "hello")))
            .build());

        var resMap = new com.pulumi.simple.Resource("resMap", com.pulumi.simple.ResourceArgs.builder()
            .value(complex.outputMap().applyValue(_outputMap -> java.util.Objects.equals(_outputMap.get("x"), "hello")))
            .build());

        var resObject = new com.pulumi.simple.Resource("resObject", com.pulumi.simple.ResourceArgs.builder()
            .value(complex.outputObject().applyValue(_outputObject -> java.util.Objects.equals(_outputObject.output(), "hello")))
            .build());

        ctx.export("out", unknown.output());
        ctx.export("outArray", complex.outputArray().applyValue(_outputArray -> _outputArray.get(0)));
        ctx.export("outMap", complex.outputMap().applyValue(_outputMap -> _outputMap.get("x")));
        ctx.export("outObject", complex.outputObject().applyValue(_outputObject -> _outputObject.output()));
    }
}
