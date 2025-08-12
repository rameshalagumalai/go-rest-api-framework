package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

var emptyRequestData = &RequestData{}

func GetApiRequestData(request *http.Request, getPathParamsObject dataFunc, requestConfig RequestConfig) (*RequestData, error) {
	var requestData RequestData

	if request.Method == http.MethodPost || request.Method == http.MethodPut {
		var getPayload = requestConfig.getPayloadObject
		if getPayload != nil {
			var payload = getPayload()
			var convErr = json.NewDecoder(request.Body).Decode(payload)
			if convErr != nil {
				return emptyRequestData, convErr
			}

			// var validateErr = validateRequestParameters(payload)
			// if validateErr != nil {
			// 	return emptyRequestData, validateErr
			// }

			requestData.payload = payload
		}
	}

	if getPathParamsObject != nil {
		var pathParams = getPathParamsObject()
		var patternSegments = strings.Split(request.Pattern, "/")
		var pathSegments = strings.Split(request.URL.Path, "/")
		var pathParamsMap = make(map[string]string)
		for i, segment := range patternSegments {
			if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
				var paramName = segment[1 : len(segment)-1]
				pathParamsMap[paramName] = pathSegments[i]
			}
		}
		if len(pathParamsMap) > 0 {
			var pathMapJson []byte
			var ppErr error

			pathMapJson, ppErr = json.Marshal(pathParamsMap)
			if ppErr != nil {
				return emptyRequestData, ppErr
			}

			ppErr = json.Unmarshal(pathMapJson, pathParams)
			if ppErr != nil {
				return emptyRequestData, ppErr
			}

			// var validateErr = validateRequestParameters(pathParams)
			// if validateErr != nil {
			// 	return emptyRequestData, validateErr
			// }
		}
		requestData.pathParams = pathParams
	}

	var getQueryParams = requestConfig.getQueryParamsObject
	if getQueryParams != nil {
		var queryParams = requestConfig.getQueryParamsObject()
		var queryParamsMap = request.URL.Query()
		var queryMapJson []byte
		var qpErr error

		queryMapJson, qpErr = json.Marshal(queryParamsMap)
		if qpErr != nil {
			return emptyRequestData, qpErr
		}

		qpErr = json.Unmarshal(queryMapJson, queryParams)
		if qpErr != nil {
			return emptyRequestData, qpErr
		}

		// var validateErr = validateRequestParameters(queryParams)
		// if validateErr != nil {
		// 	return emptyRequestData, validateErr
		// }

		requestData.queryParams = queryParams
	}

	return &requestData, nil
}

func validateRequestParameters(requestParameter any) error {
	var structValue = reflect.ValueOf(requestParameter)
	var structType = structValue.Type()
	fmt.Println(structType)
	var numberOfFields = structValue.NumField()

	for i := 0; i < numberOfFields; i++ {
		var fieldType = structType.Field(i)
		var fieldKind = fieldType.Type.Kind()
		var fieldValue = structValue.Field(i)

		// TODO: Need to check for interface also
		if fieldKind == reflect.Struct {
			validateRequestParameters(fieldValue.Interface())
			continue
		}

		var tags = fieldType.Tag
		if tags == "" {
			continue
		}

		var nodeName string
		var tagValue string 
		var isTagPresent bool
		var allowedMinLength = 0

		tagValue, isTagPresent = tags.Lookup("json")
		if isTagPresent {
			nodeName = tagValue
		} else {
			nodeName = fieldType.Name
		}

		tagValue, isTagPresent = tags.Lookup("minLen")
		var minLenErr error
		if isTagPresent {
			allowedMinLength, minLenErr = validateLen(true, fieldValue.Len(), tagValue, nodeName)
			if minLenErr != nil {
				return minLenErr
			}
		}

		tagValue, isTagPresent = tags.Lookup("maxLen")
		if isTagPresent {
			var _, maxLenErr = validateLen(true, fieldValue.Len(), tagValue, nodeName)
			if maxLenErr != nil {
				return maxLenErr
			}
		}

		if fieldKind == reflect.String {
			var fieldValueString = fieldValue.String()
			if allowedMinLength != 0 || fieldValueString != "" {
				tagValue, isTagPresent = tags.Lookup("regex")
				if isTagPresent {
					var matches, _ = regexp.MatchString(tagValue, fieldValueString)
					if !matches {
						return NewAppError(-1, "Invalid value passed for " + nodeName)
					}
				}
			}
		}
	}

	return nil
}

func validateLen(isMin bool, fieldLength int, allowedLength string, nodeName string) (int, error) {
	var allowedLengthVal, _ = strconv.Atoi(allowedLength)

	if isMin {
		if fieldLength < allowedLengthVal {
			return 0, NewAppError(-1, nodeName + " must have minimum of " + allowedLength + " characters")
		}
	} else {
		if fieldLength > allowedLengthVal {
			return 0, NewAppError(-1, nodeName + " must have maximum of " + allowedLength + " characters")
		}
	}

	return allowedLengthVal, nil
}
