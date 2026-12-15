package com.pulumi.codegen.internal;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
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

    public static Object lookup(Map<String, ?> map, String key) {
        return map.get(key);
    }
}
