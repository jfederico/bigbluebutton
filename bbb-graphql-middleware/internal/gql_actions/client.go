package gql_actions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"bbb-graphql-middleware/config"
	"bbb-graphql-middleware/internal/common"

	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

var graphqlActionsUrl = config.GetConfig().GraphqlActions.Url

func GraphqlActionsClient(
	browserConnection *common.BrowserConnection,
) error {
	browserConnection.Logger.Debug("Starting GraphqlActionsClient")
	defer browserConnection.Logger.Debug("Finished GraphqlActionsClient")

RangeLoop:
	for {
		select {
		case <-browserConnection.Context.Done():
			break RangeLoop
		case <-browserConnection.GraphqlActionsContext.Done():
			browserConnection.Logger.Debug("GraphqlActionsContext cancelled!")
			break RangeLoop
		case received := <-browserConnection.FromBrowserToGqlActionsChannel.ReceiveChannel():
			{
				if received == nil {
					continue
				}

				// The reader decodes the message and decides its operation before it routes it here; a
				// message it could not decode is decoded here, as before, and decided with the same
				// function.
				browserMessage := received.Subscribe
				if browserMessage == nil {
					browserMessage = &common.BrowserSubscribeMessage{}
					err := json.Unmarshal(received.Raw, browserMessage)
					if err != nil {
						browserConnection.Logger.Errorf("failed to unmarshal message: %v", err)
						continue
					}
				}
				operation := received.Operation
				if operation == nil {
					operation = common.DecideOperation(browserMessage.Payload.Query, browserMessage.Payload.OperationName)
				}

				if browserMessage.Type == "subscribe" {
					// The name decided from the document, or the operationName field when there is none.
					operationName := operation.NameOr(browserMessage.Payload.OperationName)

					if config.GetConfig().Server.MaxMutationLength > 0 {
						mutationLength := len(browserMessage.Payload.Query)
						if mutationLength > config.GetConfig().Server.MaxMutationLength {
							common.RecordQueryRejection(common.QueryRejectedMaxMutationLength)
							sendErrorMessage(
								browserConnection,
								browserMessage.ID,
								fmt.Sprintf(
									"Mutation failed (%s): Length %d and the max allowed is %d",
									operationName,
									mutationLength, config.GetConfig().Server.MaxMutationLength))
							continue
						}
					}

					// Rate limiter from config max_connection_mutations_per_minute
					if !mutationAllowed(browserConnection.FromBrowserToGqlActionsRateLimiter) {
						sendErrorMessage(
							browserConnection,
							browserMessage.ID,
							fmt.Sprintf("Mutation failed (%s): Rate limit exceeded - Maximum %d mutations per minute allowed",
								operationName,
								config.GetConfig().Server.MaxConnectionMutationsPerMinute,
							),
						)

						continue
					}

					// Only a mutation is executed here. Any other operation that reaches this client
					// (a message the reader routed on its text) is refused, rather than answered as
					// done.
					if operation.Type != common.Mutation {
						sendErrorMessage(
							browserConnection,
							browserMessage.ID,
							fmt.Sprintf("Mutation failed (%s): the operation is not a mutation", operationName),
						)
						continue
					}

					request, err := resolveMutation(operation, browserMessage.Payload.OperationName, browserMessage.Payload.Variables)
					if err != nil {
						sendErrorMessage(
							browserConnection,
							browserMessage.ID,
							fmt.Sprintf("Mutation failed (%s): It was not able to parse graphQL query: %s",
								operationName,
								err.Error(),
							),
						)
						continue
					}
					if err = SendGqlActionsRequest(request.Action, request.Inputs, browserConnection.BBBWebSessionVariables, browserConnection.Logger); err != nil {
						sendErrorMessage(
							browserConnection,
							browserMessage.ID,
							fmt.Sprintf("Mutation failed (%s): It was not able to send the request to Graphql Actions: %s",
								operationName,
								err.Error(),
							),
						)
						continue
					}
					// Add Prometheus Metrics
					common.GqlMutationsCounter.With(prometheus.Labels{"operationName": common.MetricOperationName(operationName)}).Inc()

					// The result, under the mutation's response key, and __typename where it was asked.
					data := map[string]interface{}{request.ResponseKey: true}
					for _, key := range request.Typenames {
						data[key] = mutationRootTypename
					}

					// Action sent successfully, return data msg to client
					browserResponseData := map[string]interface{}{
						"id":      browserMessage.ID,
						"type":    "next",
						"payload": map[string]interface{}{"data": data},
					}
					jsonDataNext, _ := json.Marshal(browserResponseData)
					browserConnection.FromHasuraToBrowserChannel.SendWait(browserConnection.Context, jsonDataNext)

					// Return complete msg to client
					browserResponseComplete := map[string]interface{}{
						"id":   browserMessage.ID,
						"type": "complete",
					}
					jsonDataComplete, _ := json.Marshal(browserResponseComplete)
					browserConnection.FromHasuraToBrowserChannel.SendWait(browserConnection.Context, jsonDataComplete)
				}

				// Fallback to Hasura was disabled (keeping the code temporarily)
				// fromBrowserToHasuraChannel.Send(fromBrowserMessage)
			}
		}
	}

	return nil
}

func SendGqlActionsRequest(funcName string, inputs map[string]interface{}, sessionVariables map[string]string, bcLogger *log.Entry) error {
	logger := bcLogger.WithField("funcName", funcName).WithField("inputs", inputs)

	data := GqlActionsRequestBody{
		Action: GqlActionsAction{
			Name: funcName,
		},
		Input:            inputs,
		SessionVariables: sessionVariables,
	}

	if funcName == "userSetConnectionAlive" {
		if traceLog, traceLogExists := inputs["traceLog"]; traceLogExists && traceLog != "" {
			meetingId := sessionVariables["x-hasura-meetingid"]
			userId := sessionVariables["x-hasura-userid"]
			logger.Infof("Received %s meetingId=%s userId=%s", traceLog, meetingId, userId)

			now := time.Now().UTC()
			data.Input["traceLog"] = fmt.Sprintf("%s@gqlmiddleware|%s", traceLog, now.Format("2006-01-02T15:04:05.000Z"))
		}
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if graphqlActionsUrl == "" {
		return fmt.Errorf("No Graphql Actions Url (BBB_GRAPHQL_MIDDLEWARE_GRAPHQL_ACTIONS_URL) set, aborting")
	}

	startedAt := time.Now()

	response, err := http.Post(graphqlActionsUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer response.Body.Close()

	totalDurationMillis := time.Since(startedAt).Milliseconds()
	logger = logger.WithField("duration", fmt.Sprintf("%v ms", totalDurationMillis)).WithField("statusCode", response.StatusCode)

	logger.Tracef("Executed!")
	if totalDurationMillis > 100 {
		logger.Infof("Took too long to execute!")
	}

	if response.StatusCode != 200 {
		body, err := ioutil.ReadAll(response.Body)
		if err != nil {
			fmt.Println("Error reading response body:", err)
		}

		var result map[string]interface{}
		err = json.Unmarshal(body, &result)
		if err == nil {
			if message, ok := result["message"].(string); ok {
				logger.Errorf(string(jsonData), message, err)
				return fmt.Errorf("graphql actions request failed: %s", message)
			}
		}

		return fmt.Errorf("graphql actions request failed: %s", response.Status)
	}

	return nil
}

type GqlActionsRequestBody struct {
	Action           GqlActionsAction       `json:"action"`
	Input            map[string]interface{} `json:"input"`
	SessionVariables map[string]string      `json:"session_variables"`
}

type GqlActionsAction struct {
	Name string `json:"name"`
}

func sendErrorMessage(browserConnection *common.BrowserConnection, messageId string, errorMessage string) {
	browserConnection.Logger.Error(errorMessage)

	// Error on sending action, return error msg to client
	browserResponseData := map[string]interface{}{
		"id":   messageId,
		"type": "error",
		"payload": []interface{}{
			map[string]interface{}{
				"message": errorMessage,
			},
		},
	}
	jsonDataError, _ := json.Marshal(browserResponseData)
	browserConnection.FromHasuraToBrowserChannel.SendWait(browserConnection.Context, jsonDataError)

	// Return complete msg to client
	browserResponseComplete := map[string]interface{}{
		"id":   messageId,
		"type": "complete",
	}
	jsonDataComplete, _ := json.Marshal(browserResponseComplete)
	browserConnection.FromHasuraToBrowserChannel.SendWait(browserConnection.Context, jsonDataComplete)
}

// mutationAllowed takes a token from the connection's mutation rate limiter, counting the
// mutations it rejects.
func mutationAllowed(limiter *rate.Limiter) bool {
	if limiter.Allow() {
		return true
	}
	common.GqlMutationRateLimitExceededCounter.Inc()
	return false
}
