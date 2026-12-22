package com.pulumi.resources;

import com.pulumi.core.Alias;
import com.pulumi.core.Output;
import com.pulumi.core.internal.annotations.InternalUse;

import javax.annotation.Nullable;
import java.util.List;
import java.util.Objects;
import java.util.Optional;
import java.util.stream.Stream;

import static com.pulumi.resources.Resources.mergeNullableList;
import static java.util.stream.Collectors.toList;

/**
 * ResourceOptions is a bag of optional settings that control a resource's behavior.
 */
public abstract class ResourceOptions {
    @Nullable
    protected Output<String> id;
    @Nullable
    protected Resource parent;
    @Nullable
    protected Output<List<Resource>> dependsOn;
    @Nullable
    protected Boolean protect;
    @Nullable
    protected List<String> ignoreChanges;
    @Nullable
    protected String version;
    @Nullable
    protected ProviderResource provider;
    @Nullable
    protected CustomTimeouts customTimeouts;
    @Nullable
    protected List<ResourceTransformation> resourceTransformations;
    @Nullable
    protected List<Output<Alias>> aliases;
    @Nullable
    protected String urn;
    @Nullable
    protected List<String> replaceOnChanges;
    @Nullable
    protected Boolean retainOnDelete;
    @Nullable
    protected String pluginDownloadURL;
    @Nullable
    protected List<String> hideDiffs;
    @Nullable
    protected List<Resource> replaceWith;
    @Nullable
    protected Output<?> replacementTrigger;
    @Nullable
    protected Resource deletedWith;

    protected ResourceOptions() { /* empty */ }

    protected ResourceOptions(
            @Nullable Output<String> id,
            @Nullable Resource parent,
            @Nullable Output<List<Resource>> dependsOn,
            @Nullable Boolean protect,
            @Nullable List<String> ignoreChanges,
            @Nullable String version,
            @Nullable ProviderResource provider,
            @Nullable CustomTimeouts customTimeouts,
            @Nullable List<ResourceTransformation> resourceTransformations,
            @Nullable List<Output<Alias>> aliases,
            @Nullable String urn,
            @Nullable List<String> replaceOnChanges,
            @Nullable Boolean retainOnDelete,
            @Nullable String pluginDownloadURL,
            @Nullable List<String> hideDiffs,
            @Nullable List<Resource> replaceWith,
            @Nullable Output<?> replacementTrigger
    ) {
        this(id, parent, dependsOn, protect, ignoreChanges, version, provider, customTimeouts,
                resourceTransformations, aliases, urn, replaceOnChanges, retainOnDelete, pluginDownloadURL, hideDiffs,
                replaceWith, replacementTrigger, null);
    }

    protected ResourceOptions(
            @Nullable Output<String> id,
            @Nullable Resource parent,
            @Nullable Output<List<Resource>> dependsOn,
            @Nullable Boolean protect,
            @Nullable List<String> ignoreChanges,
            @Nullable String version,
            @Nullable ProviderResource provider,
            @Nullable CustomTimeouts customTimeouts,
            @Nullable List<ResourceTransformation> resourceTransformations,
            @Nullable List<Output<Alias>> aliases,
            @Nullable String urn,
            @Nullable List<String> replaceOnChanges,
            @Nullable Boolean retainOnDelete,
            @Nullable String pluginDownloadURL,
            @Nullable List<String> hideDiffs,
            @Nullable List<Resource> replaceWith,
            @Nullable Output<?> replacementTrigger,
            @Nullable Resource deletedWith
    ) {
        this.id = id;
        this.parent = parent;
        this.dependsOn = dependsOn;
        this.protect = protect;
        this.ignoreChanges = ignoreChanges;
        this.version = version;
        this.provider = provider;
        this.customTimeouts = customTimeouts;
        this.resourceTransformations = resourceTransformations;
        this.aliases = aliases;
        this.urn = urn;
        this.replaceOnChanges = replaceOnChanges;
        this.retainOnDelete = retainOnDelete;
        this.pluginDownloadURL = pluginDownloadURL;
        this.hideDiffs = hideDiffs;
        this.replaceWith = replaceWith;
        this.replacementTrigger = replacementTrigger;
        this.deletedWith = deletedWith;
    }

    @SuppressWarnings("unchecked")
    protected static abstract class Builder<T extends ResourceOptions, B extends Builder<T, B>> {

        protected final T options;

        protected Builder(T options) {
            this.options = options;
        }

        /**
         * @see #id(String)
         */
        public B id(@Nullable Output<String> id) {
            options.id = id;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional existing ID to load, rather than create.
         */
        public B id(@Nullable String id) {
            options.id = Output.ofNullable(id);
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional parent resource to which this resource belongs.
         */
        public B parent(@Nullable Resource parent) {
            options.parent = parent;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * Optional additional explicit dependencies on other resources.
         */
        public B dependsOn(Resource... dependsOn) {
            return this.dependsOn(List.of(dependsOn));
        }

        /**
         * @see #dependsOn(Resource...)
         */
        public B dependsOn(@Nullable Output<List<Resource>> dependsOn) {
            options.dependsOn = dependsOn;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * @see #dependsOn(Resource...)
         */
        public B dependsOn(@Nullable List<Resource> dependsOn) {
            options.dependsOn = Output.ofNullable(dependsOn);
            //noinspection unchecked
            return (B) this;
        }

        /**
         * When set to true, protect ensures this resource cannot be deleted.
         */
        public B protect(boolean protect) {
            options.protect = protect;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * @see #protect(boolean)
         */
        public B protect(@Nullable Boolean protect) {
            options.protect = protect;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * Ignore changes to any of the specified properties.
         */
        public B ignoreChanges(String... ignoreChanges) {
            return this.ignoreChanges(List.of(ignoreChanges));
        }

        /**
         * Ignore changes to any of the specified properties.
         */
        public B ignoreChanges(@Nullable List<String> ignoreChanges) {
            options.ignoreChanges = ignoreChanges;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional version, corresponding to the version of the provider plugin that should be
         * used when operating on this resource. This version overrides the version information
         * inferred from the current package and should rarely be used.
         */
        public B version(@Nullable String version) {
            options.version = version;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional provider to use for this resource's CRUD operations. If no provider is
         * supplied, the default provider for the resource's package will be used. The default
         * provider is pulled from the parent's provider bag (@see {@link ComponentResourceOptions#getProviders()}).
         * <p>
         * If this is a @see {@link ComponentResourceOptions} do not provide both @see {@link #provider}
         * and @see {@link ComponentResourceOptions#getProviders()}.
         */
        public B provider(@Nullable ProviderResource provider) {
            options.provider = provider;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional CustomTimeouts configuration.
         */
        public B customTimeouts(@Nullable CustomTimeouts customTimeouts) {
            options.customTimeouts = customTimeouts;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * Optional list of transformations to apply to this resource during construction.
         * The transformations are applied in order, and are applied prior to transformation
         * applied to parent walking from the resource up to the stack.
         */
        public B resourceTransformations(ResourceTransformation... resourceTransformations) {
            return this.resourceTransformations(List.of(resourceTransformations));
        }

        /**
         * @see #resourceTransformations(ResourceTransformation...)
         */
        public B resourceTransformations(@Nullable List<ResourceTransformation> resourceTransformations) {
            options.resourceTransformations = resourceTransformations;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional list of aliases to treat this resource as matching.
         */
        public B aliases(Alias... aliases) {
            return this.aliases(Stream.of(aliases)
                    .map(Output::of)
                    .collect(toList()));
        }

        /**
         * @see #aliases(Alias...)
         */
        @SafeVarargs
        @SuppressWarnings("varargs")
        public final B aliases(Output<Alias>... aliases) {
            return this.aliases(List.of(aliases));
        }

        /**
         * @see #aliases(Alias...)
         */
        public B aliases(@Nullable List<Output<Alias>> aliases) {
            options.aliases = aliases;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * The URN of a previously-registered resource of this type to read from the engine.
         */
        public B urn(@Nullable String urn) {
            options.urn = urn;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * Changes to any of these property paths will force a replacement.
         * If this list includes `"*"`, changes to any properties will force a replacement.
         * Initialization errors from previous deployments will require replacement
         * instead of update only if `"*"` is passed.
         */
        public B replaceOnChanges(String... replaceOnChanges) {
            return this.replaceOnChanges(List.of(replaceOnChanges));
        }

        /**
         * @see #replaceOnChanges(String...)
         */
        public B replaceOnChanges(@Nullable List<String> replaceOnChanges) {
            options.replaceOnChanges = replaceOnChanges;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * If set to True, the providers Delete method will not be called for this resource.
         */
        public B retainOnDelete(boolean retainOnDelete) {
            options.retainOnDelete = retainOnDelete;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * @see #retainOnDelete(boolean)
         */
        public B retainOnDelete(@Nullable Boolean retainOnDelete) {
            options.retainOnDelete = retainOnDelete;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * An optional URL, corresponding to the url from which the provider plugin that should be
         * used when operating on this resource is downloaded from. This URL overrides the download URL
         * inferred from the current package and should rarely be used.
         */
        public B pluginDownloadURL(@Nullable String pluginDownloadURL) {
            //noinspection unchecked
            options.pluginDownloadURL = pluginDownloadURL;
            return (B) this;
        }

        /**
         * Hide diffs collapses the diff of any mentioned property paths.
         */
        public B hideDiffs(String... hideDiffs) {
            return this.hideDiffs(List.of(hideDiffs));
        }

        /**
         * @see #hideDiffs(String...)
         */
        public B hideDiffs(@Nullable List<String> hideDiffs) {
            options.hideDiffs = hideDiffs;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * If set, this resource will also be replaced whenever any of the provided resources are replaced.
         */
        public B replaceWith(Resource... replaceWith) {
            return this.replaceWith(List.of(replaceWith));
        }

        /**
         * @see #replaceWith(Resource...)
         */
        public B replaceWith(@Nullable List<Resource> replaceWith) {
            options.replaceWith = replaceWith;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * If set, the engine will diff this with the last recorded value, and trigger a replace if they are not equal.
         * Note that if either value is null, no comparison is done and no replacement is triggered. This means that the
         * replacement trigger only applies to two subsequent deployments with defined triggers.
         */
        public B replacementTrigger(@Nullable Output<?> replacementTrigger) {
            options.replacementTrigger = replacementTrigger;
            //noinspection unchecked
            return (B) this;
        }

        /**
         * If set, the providers Delete method will not be called for this resource
         * if the specified resource is being deleted as well.
         */
        public B deletedWith(@Nullable Resource deletedWith) {
            options.deletedWith = deletedWith;
            //noinspection unchecked
            return (B) this;
        }
    }

    /**
     * @see Builder#id(String)
     */
    public Optional<Output<String>> getId() {
        return Optional.ofNullable(id);
    }

    /**
     * @see Builder#parent(Resource)
     */
    public Optional<Resource> getParent() {
        return Optional.ofNullable(parent);
    }

    /**
     * @see Builder#dependsOn(Resource...)
     */
    public Output<List<Resource>> getDependsOn() {
        return this.dependsOn == null ? Output.ofList() : this.dependsOn;
    }

    /**
     * @see Builder#protect(boolean)
     */
    public boolean isProtect() {
        return protect != null && protect;
    }

    /**
     * @see Builder#protect(Boolean)
     */
    public Optional<Boolean> getProtect() {
        return Optional.ofNullable(protect);
    }

    /**
     * @see Builder#ignoreChanges(String...)
     */
    public List<String> getIgnoreChanges() {
        return this.ignoreChanges == null ? List.of() : List.copyOf(this.ignoreChanges);
    }

    /**
     * @see Builder#version(String)
     */
    public Optional<String> getVersion() {
        return Optional.ofNullable(version);
    }

    /**
     * @see Builder#provider(ProviderResource)
     */
    public Optional<ProviderResource> getProvider() {
        return Optional.ofNullable(provider);
    }

    /**
     * @see Builder#customTimeouts(CustomTimeouts)
     */
    public Optional<CustomTimeouts> getCustomTimeouts() {
        return Optional.ofNullable(customTimeouts);
    }

    /**
     * @see Builder#resourceTransformations(ResourceTransformation...)
     */
    public List<ResourceTransformation> getResourceTransformations() {
        return this.resourceTransformations == null ? List.of() : List.copyOf(this.resourceTransformations);
    }

    /**
     * @see Builder#aliases(Alias...)
     */
    public List<Output<Alias>> getAliases() {
        return this.aliases == null ? List.of() : List.copyOf(this.aliases);
    }

    /**
     * @see Builder#urn(String)
     */
    public Optional<String> getUrn() {
        return Optional.ofNullable(urn);
    }

    /**
     * @see Builder#replaceOnChanges(String...)
     */
    public List<String> getReplaceOnChanges() {
        return this.replaceOnChanges == null ? List.of() : List.copyOf(this.replaceOnChanges);
    }

    /**
     * @see Builder#retainOnDelete(boolean)
     */
    public boolean isRetainOnDelete() {
        return this.retainOnDelete != null && this.retainOnDelete;
    }

    /**
     * @see Builder#retainOnDelete(Boolean)
     */
    public Optional<Boolean> getRetainOnDelete() {
        return Optional.ofNullable(this.retainOnDelete);
    }

    /**
     * @see Builder#pluginDownloadURL(String)
     */
    public Optional<String> getPluginDownloadURL() {
        return Optional.ofNullable(this.pluginDownloadURL);
    }

    /**
     * @see Builder#hideDiffs(String...)
     */
    public List<String> getHideDiffs() {
        return this.hideDiffs == null ? List.of() : List.copyOf(this.hideDiffs);
    }

    /**
     * @see Builder#replaceWith(Resource...)
     */
    public List<Resource> getReplaceWith() {
        return this.replaceWith == null ? List.of() : List.copyOf(this.replaceWith);
    }

    /**
     * @see Builder#replacementTrigger(Output)
     */
    public Optional<Output<?>> getReplacementTrigger() {
        return Optional.ofNullable(this.replacementTrigger);
    }

    /**
     * @see Builder#deletedWith(Resource)
     */
    public Optional<Resource> getDeletedWith() {
        return Optional.ofNullable(this.deletedWith);
    }


    @InternalUse
    protected static <T extends ResourceOptions> T mergeSharedOptions(T options1, T options2) {
        return mergeSharedOptions(options1, options2, null);
    }

    @InternalUse
    protected static <T extends ResourceOptions> T mergeSharedOptions(T options1, T options2, @Nullable Output<String> id) {
        Objects.requireNonNull(options1);
        Objects.requireNonNull(options2);

        options1.id = options2.id == null ? options1.id : options2.id;
        options1.parent = options2.parent == null ? options1.parent : options2.parent;
        options1.protect = options2.protect == null ? options1.protect : options2.protect;
        options1.urn = options2.urn == null ? options1.urn : options2.urn;
        options1.version = options2.version == null ? options1.version : options2.version;
        options1.provider = options2.provider == null ? options1.provider : options2.provider;
        options1.customTimeouts = options2.customTimeouts == null ? options1.customTimeouts : options2.customTimeouts;

        options1.ignoreChanges = mergeNullableList(options1.ignoreChanges, options2.ignoreChanges);
        options1.resourceTransformations = mergeNullableList(options1.resourceTransformations, options2.resourceTransformations);
        options1.aliases = mergeNullableList(options1.aliases, options2.aliases);
        options1.replaceOnChanges = mergeNullableList(options1.replaceOnChanges, options2.replaceOnChanges);
        options1.retainOnDelete = options2.retainOnDelete == null ? options1.retainOnDelete : options2.retainOnDelete;
        options1.pluginDownloadURL = options2.pluginDownloadURL == null ? options1.pluginDownloadURL : options2.pluginDownloadURL;
        options1.hideDiffs = mergeNullableList(options1.hideDiffs, options2.hideDiffs);
        options1.dependsOn = Output.concatList(options1.dependsOn, options2.dependsOn);
        options1.replaceWith = mergeNullableList(options1.replaceWith, options2.replaceWith);
        options1.replacementTrigger = options2.replacementTrigger == null ? options1.replacementTrigger : options2.replacementTrigger;
        options1.deletedWith = options2.deletedWith == null ? options1.deletedWith : options2.deletedWith;

        // Override the ID if one was specified for consistency with other language SDKs.
        options1.id = id == null ? options1.id : id;
        return options1;
    }
}
