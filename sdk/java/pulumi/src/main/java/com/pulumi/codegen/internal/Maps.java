package com.pulumi.codegen.internal;

import com.pulumi.core.TypeShape;
import com.pulumi.core.annotations.CustomType;
import com.pulumi.core.internal.Optionals;

import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.TreeMap;

public class Maps {
    public static <V> List<Map<String, Object>> entries(Map<String, V> map) {
        var sorted = new TreeMap<String, V>(map);
        var results = new ArrayList<Map<String, Object>>(sorted.size());
        for (var entry : sorted.entrySet()) {
            var result = new LinkedHashMap<String, Object>();
            result.put("key", entry.getKey());
            result.put("value", entry.getValue());
            results.add(result);
        }
        return results;
    }

    @SuppressWarnings("unchecked")
    public static <V> V lookup(Map<String, ?> map, String key, V defaultValue) {
        return map.containsKey(key) ? (V) map.get(key) : defaultValue;
    }

    public static Map<String, Object> toMap(Object object) {
        if (object instanceof Optional) {
            object = ((Optional<?>) object).orElse(null);
        }
        var result = new LinkedHashMap<String, Object>();
        if (object == null) {
            return result;
        }
        var type = object.getClass();
        var builderType = TypeShape.of(type).getAnnotatedClass(CustomType.Builder.class);
        for (var setter : builderType.getDeclaredMethods()) {
            if (!setter.isAnnotationPresent(CustomType.Setter.class)) {
                continue;
            }
            Object value;
            try {
                value = type.getMethod(setter.getName()).invoke(object);
            } catch (NoSuchMethodException | IllegalAccessException | InvocationTargetException ex) {
                throw new IllegalStateException(String.format("Unexpected exception: %s", ex.getMessage()), ex);
            }
            if (value instanceof Optional) {
                value = ((Optional<?>) value).orElse(null);
            }
            if (value == null) {
                continue;
            }
            result.put(extractSetterName(setter), value);
        }
        return result;
    }

    private static String extractSetterName(Method method) {
        var annotation = method.getAnnotation(CustomType.Setter.class);
        return Optional.ofNullable(annotation)
                .map(CustomType.Setter::value)
                .flatMap(Optionals::ofBlank)
                .orElseGet(method::getName);
    }
}
