package gql_actions

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"bbb-graphql-middleware/internal/common"

	"github.com/graphql-go/graphql/language/ast"
)

// mutationRootTypename is the name of Hasura's mutation root type: the answer to __typename.
const mutationRootTypename = "mutation_root"

// mutationRequest is what one mutation operation asks bbb-graphql-actions to run.
type mutationRequest struct {
	// Action is the name of the mutation field: the action bbb-graphql-actions runs.
	Action string
	// ResponseKey is where its result goes in data: its alias, or its name.
	ResponseKey string
	// Inputs are its arguments by name, resolved from literals and variables.
	Inputs map[string]interface{}
	// Typenames are the response keys of the __typename fields selected beside it.
	Typenames []string
}

// resolveMutation reads, from the operation the document selects, the one mutation it runs and its
// arguments. It uses the document the reader parsed, so it reads what GraphQL reads: the operation
// operationName chooses, fields through fragments, aliases, and arguments written as literals or
// as variables (with their defaults). An operation that selects more than one mutation is refused,
// rather than running only the first. An operationName that names no operation in the document is
// refused, as Hasura refuses it for queries and subscriptions.
func resolveMutation(operation *common.Operation, operationName string, variables map[string]interface{}) (mutationRequest, error) {
	definition := operation.Definition
	if definition == nil {
		switch {
		case operation.ParseError != nil:
			return mutationRequest{}, fmt.Errorf("the document does not parse: %v", operation.ParseError)
		case operation.Document != nil && operationName != "":
			return mutationRequest{}, fmt.Errorf("no operation in the document is named %q", operationName)
		case operation.Document != nil:
			return mutationRequest{}, errors.New("the document has several operations: operationName must choose one")
		default:
			return mutationRequest{}, errors.New("the document was not parsed")
		}
	}

	r := resolver{variables: variables, defaults: map[string]ast.Value{}}
	for _, definition := range definition.VariableDefinitions {
		if definition.Variable != nil && definition.Variable.Name != nil && definition.DefaultValue != nil {
			r.defaults[definition.Variable.Name.Value] = definition.DefaultValue
		}
	}

	var request mutationRequest
	var actions []string
	for _, field := range common.RootFieldNodes(operation.Document, definition.SelectionSet) {
		if field.Name == nil {
			continue
		}
		included, err := r.included(field.Directives)
		if err != nil {
			return mutationRequest{}, err
		}
		if !included {
			continue
		}
		key := field.Name.Value
		if field.Alias != nil {
			key = field.Alias.Value
		}
		if field.Name.Value == "__typename" {
			request.Typenames = append(request.Typenames, key)
			continue
		}
		actions = append(actions, field.Name.Value)
		if len(actions) > 1 {
			continue
		}
		request.Action, request.ResponseKey = field.Name.Value, key
		request.Inputs = map[string]interface{}{}
		for _, argument := range field.Arguments {
			if argument.Name == nil {
				continue
			}
			value, present, err := r.value(argument.Value)
			if err != nil {
				return mutationRequest{}, fmt.Errorf("argument %s: %w", argument.Name.Value, err)
			}
			if present {
				request.Inputs[argument.Name.Value] = value
			}
		}
	}

	switch len(actions) {
	case 0:
		return mutationRequest{}, errors.New("the operation selects no mutation")
	case 1:
		return request, nil
	default:
		return mutationRequest{}, fmt.Errorf("an operation may run one mutation, this one selects %d: %s",
			len(actions), strings.Join(actions, ", "))
	}
}

// resolver gives argument values: literals as their GraphQL types, variables from those sent, or
// from their defaults.
type resolver struct {
	variables map[string]interface{}
	defaults  map[string]ast.Value
}

// value resolves one value. present is false for a variable that was not sent and has no default:
// the argument is then left out, as before.
func (r resolver) value(value ast.Value) (interface{}, bool, error) {
	switch v := value.(type) {
	case *ast.Variable:
		if v.Name == nil {
			return nil, false, errors.New("a variable without a name")
		}
		if sent, ok := r.variables[v.Name.Value]; ok {
			return sent, true, nil
		}
		if defaultValue, ok := r.defaults[v.Name.Value]; ok {
			return r.value(defaultValue)
		}
		return nil, false, nil
	case *ast.IntValue:
		n, err := strconv.ParseInt(v.Value, 10, 64)
		if err != nil {
			return nil, false, fmt.Errorf("integer %s: %w", v.Value, err)
		}
		return n, true, nil
	case *ast.FloatValue:
		f, err := strconv.ParseFloat(v.Value, 64)
		if err != nil {
			return nil, false, fmt.Errorf("float %s: %w", v.Value, err)
		}
		return f, true, nil
	case *ast.StringValue:
		return v.Value, true, nil
	case *ast.BooleanValue:
		return v.Value, true, nil
	case *ast.EnumValue:
		// Its name: html5 sends sharedNotesSetPinned(sharedNotesExtId: notes) and its handler reads
		// the string "notes".
		return v.Value, true, nil
	case *ast.ListValue:
		list := make([]interface{}, 0, len(v.Values))
		for _, item := range v.Values {
			resolved, _, err := r.value(item) // a variable not sent is null in a list
			if err != nil {
				return nil, false, err
			}
			list = append(list, resolved)
		}
		return list, true, nil
	case *ast.ObjectValue:
		object := map[string]interface{}{}
		for _, field := range v.Fields {
			if field == nil || field.Name == nil {
				continue
			}
			resolved, present, err := r.value(field.Value)
			if err != nil {
				return nil, false, fmt.Errorf("%s: %w", field.Name.Value, err)
			}
			if present {
				object[field.Name.Value] = resolved
			}
		}
		return object, true, nil
	}

	return nil, false, fmt.Errorf("unsupported value %T", value)
}

// included applies the @skip and @include directives of a field.
func (r resolver) included(directives []*ast.Directive) (bool, error) {
	for _, directive := range directives {
		if directive.Name == nil || (directive.Name.Value != "skip" && directive.Name.Value != "include") {
			continue
		}
		var condition interface{}
		for _, argument := range directive.Arguments {
			if argument.Name != nil && argument.Name.Value == "if" {
				resolved, _, err := r.value(argument.Value)
				if err != nil {
					return false, err
				}
				condition = resolved
			}
		}
		on, ok := condition.(bool)
		if !ok {
			return false, fmt.Errorf("@%s needs a Boolean argument if", directive.Name.Value)
		}
		if (directive.Name.Value == "skip") == on {
			return false, nil
		}
	}

	return true, nil
}
