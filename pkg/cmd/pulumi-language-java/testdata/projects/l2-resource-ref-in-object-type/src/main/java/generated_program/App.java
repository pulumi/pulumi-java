package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.objectref.referencingFirst.Widget;
import com.pulumi.objectref.referencingFirst.WidgetArgs;
import com.pulumi.objectref.referencingFirst.inputs.WidgetSettingsArgs;
import com.pulumi.objectref.referencingFirst.Gadget;
import com.pulumi.objectref.referencingFirst.GadgetArgs;
import com.pulumi.objectref.referencingFirst.inputs.WidgetRefArgs;
import com.pulumi.objectref.referencedFirst.Alpha;
import com.pulumi.objectref.referencedFirst.AlphaArgs;
import com.pulumi.objectref.referencedFirst.inputs.AlphaSettingsArgs;
import com.pulumi.objectref.referencedFirst.Beta;
import com.pulumi.objectref.referencedFirst.BetaArgs;
import com.pulumi.objectref.referencedFirst.inputs.AlphaRefArgs;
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
        var widget = new Widget("widget", WidgetArgs.builder()
            .settings(WidgetSettingsArgs.builder()
                .name("widget")
                .build())
            .build());

        var gadget = new Gadget("gadget", GadgetArgs.builder()
            .widgetRef(WidgetRefArgs.builder()
                .widget(widget)
                .build())
            .build());

        var alpha = new Alpha("alpha", AlphaArgs.builder()
            .settings(AlphaSettingsArgs.builder()
                .name("alpha")
                .build())
            .build());

        var beta = new Beta("beta", BetaArgs.builder()
            .alphaRef(AlphaRefArgs.builder()
                .alpha(alpha)
                .build())
            .build());

    }
}
