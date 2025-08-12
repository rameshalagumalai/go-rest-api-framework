package api

type ApiFunction func(requestData *RequestData) (any, error)

type ApiConfig struct {
	function               ApiFunction
	message                string
	requestConfig          RequestConfig
	isAuthenticationNeeded bool
}

type ApiConfigBuilder struct {
	function               ApiFunction
	message                string
	requestConfig          RequestConfig
	isAuthenticationNeeded bool
}

func NewApiConfigBuilder() *ApiConfigBuilder {
	return &ApiConfigBuilder{}
}

func (apiConfigBuilder *ApiConfigBuilder) SetApiFunction(function ApiFunction) *ApiConfigBuilder {
	apiConfigBuilder.function = function
	return apiConfigBuilder
}

func (apiConfigBuilder *ApiConfigBuilder) SetMessage(message string) *ApiConfigBuilder {
	apiConfigBuilder.message = message
	return apiConfigBuilder
}

func (apiConfigBuilder *ApiConfigBuilder) SetRequestConfig(requestConfig RequestConfig) *ApiConfigBuilder {
	apiConfigBuilder.requestConfig = requestConfig
	return apiConfigBuilder
}

func (apiConfigBuilder *ApiConfigBuilder) SetIsAuthenticationNeeded(isAuthenticationNeeded bool) *ApiConfigBuilder {
	apiConfigBuilder.isAuthenticationNeeded = isAuthenticationNeeded
	return apiConfigBuilder
}

func (apiConfigBuilder *ApiConfigBuilder) Build() ApiConfig {
	return ApiConfig{
		function:               apiConfigBuilder.function,
		message:                apiConfigBuilder.message,
		requestConfig:          apiConfigBuilder.requestConfig,
		isAuthenticationNeeded: apiConfigBuilder.isAuthenticationNeeded,
	}
}
