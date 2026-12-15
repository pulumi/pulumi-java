package com.pulumi.codegen.internal;

import com.google.gson.Gson;
import com.pulumi.core.Output;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

/**
 * Contains utility functions for JSON serialization used by generated Pulumi programs.
 */
public class Serialization {
    /**
     * Converts the input Map(String, Object) into a JSON string.
     * This function maps to the toJSON({...}) function from PCL.
     */
    public static String serializeJson(Map<String, Object> object) {
        var gson = new Gson();
        return gson.toJson(object);
    }

    /**
     * Converts any value (list, string, POJO, ...) into a JSON string.
     * This function maps to the toJSON(...) function from PCL for non-map arguments.
     */
    public static String serializeJson(Object object) {
        var gson = new Gson();
        return gson.toJson(object);
    }

    /**
     * Converts a value that may contain nested Output values into a JSON string.
     * This function maps to the toJSON(...) function from PCL when the argument contains outputs.
     * Any nested Output values are resolved first and their secretness is propagated to the result.
     */
    public static Output<String> serializeJsonAwaitingOutputs(Object object) {
        return resolveOutputs(object).applyValue(Serialization::serializeJson);
    }

    private static Output<Object> resolveOutputs(Object object) {
        if (object instanceof Output) {
            @SuppressWarnings("unchecked")
            var output = (Output<Object>) object;
            return output.apply(Serialization::resolveOutputs);
        }
        if (object instanceof Map) {
            var map = (Map<?, ?>) object;
            var keys = new ArrayList<String>(map.size());
            var values = new ArrayList<Output<Object>>(map.size());
            for (var entry : map.entrySet()) {
                keys.add(String.valueOf(entry.getKey()));
                values.add(resolveOutputs(entry.getValue()));
            }
            return Output.all(values).applyValue(resolved -> {
                var result = new LinkedHashMap<String, Object>();
                for (var i = 0; i < keys.size(); i++) {
                    result.put(keys.get(i), resolved.get(i));
                }
                return result;
            });
        }
        if (object instanceof List) {
            var list = (List<?>) object;
            var values = list.stream().map(Serialization::resolveOutputs).collect(Collectors.toList());
            return Output.all(values).applyValue(resolved -> new ArrayList<Object>(resolved));
        }
        return Output.ofNullable(object);
    }

    /**
     * Accepts an array of Entry(String, Object) values to build up a Map(String, Object).
     * The entries are usually created using the jsonProperty(String key, Object value) function.
     */
    @SafeVarargs
    @SuppressWarnings("varargs")
    public static Map<String, Object> jsonObject(Map.Entry<String, Object> ...entries) {
        return Map.ofEntries(entries);
    }

    /**
     * Creates an Entry(String, Object) used to build up a Map(String, Object) using jsonObject(entries) function.
     */
    public static Map.Entry<String, Object> jsonProperty(String name, Object value) {
        return Map.entry(name, value);
    }

    /**
     * Accepts an array of objects to be serialized as a JSON array.
     */
    public static Object[] jsonArray(Object ...values) {
        return values;
    }
}
