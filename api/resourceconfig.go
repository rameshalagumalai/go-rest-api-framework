package api

type ResourceConfig struct {
	getConfig           ApiConfig
	postConfig          ApiConfig
	putConfig           ApiConfig
	deleteConfig        ApiConfig
	getPathParamsObject dataFunc
}

type ResourceConfigBuilder struct {
	getConfig           ApiConfig
	postConfig          ApiConfig
	putConfig           ApiConfig
	deleteConfig        ApiConfig
	getPathParamsObject dataFunc
}

func NewResourceConfigBuilder() *ResourceConfigBuilder {
	return &ResourceConfigBuilder{}
}

func (resourceConfigBuilder *ResourceConfigBuilder) SetGetConfig(getConfig ApiConfig) *ResourceConfigBuilder {
	resourceConfigBuilder.getConfig = getConfig
	return resourceConfigBuilder
}

func (resourceConfigBuilder *ResourceConfigBuilder) SetPostConfig(postConfig ApiConfig) *ResourceConfigBuilder {
	resourceConfigBuilder.postConfig = postConfig
	return resourceConfigBuilder
}

func (resourceConfigBuilder *ResourceConfigBuilder) SetPutConfig(putConfig ApiConfig) *ResourceConfigBuilder {
	resourceConfigBuilder.putConfig = putConfig
	return resourceConfigBuilder
}

func (resourceConfigBuilder *ResourceConfigBuilder) SetDeleteConfig(deleteConfig ApiConfig) *ResourceConfigBuilder {
	resourceConfigBuilder.deleteConfig = deleteConfig
	return resourceConfigBuilder
}

func (resourceConfigBuilder *ResourceConfigBuilder) SetGetPathParamsObject(getPathParamsObject dataFunc) *ResourceConfigBuilder {
	resourceConfigBuilder.getPathParamsObject = getPathParamsObject
	return resourceConfigBuilder
}

func (resourceConfigBuilder *ResourceConfigBuilder) Build() ResourceConfig {
	return ResourceConfig{
		getConfig:           resourceConfigBuilder.getConfig,
		postConfig:          resourceConfigBuilder.postConfig,
		putConfig:           resourceConfigBuilder.putConfig,
		deleteConfig:        resourceConfigBuilder.deleteConfig,
		getPathParamsObject: resourceConfigBuilder.getPathParamsObject,
	}
}
