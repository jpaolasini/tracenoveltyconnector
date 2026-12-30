package chain

import "errors"

var (
	// ErrMissingService is returned when an operation has no service name.
	ErrMissingService = errors.New("operation has no service name")
	// ErrMissingName is returned when an operation has no span name.
	ErrMissingName = errors.New("operation has no span name")
)

// Operation is one step of a chain: a named piece of work done by a service.
// It is immutable, and two operations are equal when all their parts are.
type Operation struct {
	namespace string
	service   string
	name      string
}

// NewOperation returns an operation. The namespace may be empty, because services
// are not required to declare one.
func NewOperation(namespace, service, name string) (Operation, error) {
	if service == "" {
		return Operation{}, ErrMissingService
	}
	if name == "" {
		return Operation{}, ErrMissingName
	}
	return Operation{namespace: namespace, service: service, name: name}, nil
}

// String returns the operation as "namespace/service: name".
func (o Operation) String() string {
	if o.namespace == "" {
		return o.service + ": " + o.name
	}
	return o.namespace + "/" + o.service + ": " + o.name
}
