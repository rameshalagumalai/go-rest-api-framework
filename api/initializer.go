package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var noMethodConfiguredResponse = ApiResponse{
	Code:    -1,
	Message: "The requested http method is not configured for the resource",
}

var internalErrorResponse = ApiResponse{
	Code:    -1,
	Message: "Internal Server Error",
}

var apiConfigMap map[string]ResourceConfig

func InitializeApp(portNumber int, appApiConfigMap map[string]ResourceConfig, callBack func()) {
	apiConfigMap = appApiConfigMap
	for pattern := range apiConfigMap {
		// TODO: validate all the configurations
		http.HandleFunc(pattern, handleApiRequest)
	}

	callBack()
	http.ListenAndServe(fmt.Sprintf(":%d", portNumber), nil)
}

func handleApiRequest(response http.ResponseWriter, request *http.Request) {
	defer func() {
		var panicError = recover()
		if panicError != nil {
			fmt.Println(panicError)
			response.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(response).Encode(internalErrorResponse)
		}

		request.Body.Close()
	}()

	response.Header().Add("Content-Type", "application/json")
	response.Header().Set("Access-Control-Allow-Origin", "*")
	response.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	response.Header().Set("Access-Control-Allow-Methods", "POST, DELETE, GET, PUT")

	var pattern = request.Pattern
	var method = request.Method

	var resourceConfig = apiConfigMap[pattern]

	var apiResponse ApiResponse
	var apiError error
	var apiConfig ApiConfig

	switch method {
	case http.MethodGet:
		apiConfig = resourceConfig.getConfig
	case http.MethodPost:
		apiConfig = resourceConfig.postConfig
	case http.MethodPut:
		apiConfig = resourceConfig.putConfig
	case http.MethodDelete:
		apiConfig = resourceConfig.deleteConfig
	}

	if apiConfig.function == nil {
		apiResponse = noMethodConfiguredResponse
	} else {
		if apiConfig.isAuthenticationNeeded {

		}
		var requestData, apiReqErr = GetApiRequestData(request, resourceConfig.getPathParamsObject, apiConfig.requestConfig)
		if apiReqErr != nil {
			apiError = apiReqErr
		} else {
			apiResponse.Data, apiError = apiConfig.function(requestData)
		}
	}

	// refactor
	if apiError != nil {
		var appError *AppError
		if errors.As(apiError, &appError) {
			response.WriteHeader(http.StatusNotFound)
			apiResponse.Code = appError.Code
			apiResponse.Message = appError.Message
		} else {
			fmt.Println(apiError)
			response.WriteHeader(http.StatusInternalServerError)
			apiResponse = internalErrorResponse
		}
	} else {
		apiResponse.Message = apiConfig.message
	}

	err := json.NewEncoder(response).Encode(apiResponse)
	if err != nil {
		fmt.Println(err)
	}
}
