resource cluster "keywordprop:index:Cluster" {
}

output kubeconfig {
    value = cluster.kubeconfigs.default
}

output clusterId {
    value = cluster.id
}
