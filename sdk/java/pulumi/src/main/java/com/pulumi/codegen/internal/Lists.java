package com.pulumi.codegen.internal;

import java.util.List;

public class Lists {
    public static <T> T singleOrNone(List<T> elements) {
        if (elements.size() > 1) {
            throw new IllegalArgumentException("singleOrNone expected input list to have a single element");
        }
        return elements.isEmpty() ? null : elements.get(0);
    }
}
