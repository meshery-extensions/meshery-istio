package istio

import (
	stderrors "errors"
	"fmt"

	"github.com/layer5io/meshery-adapter-library/meshes"
)

// vetCompletedSummary starts the summary of the event sent once every vetter of
// an istio-vet run has reported. Clients such as mesheryctl wait for it.
const vetCompletedSummary = "Istio vet completed"

// streamVetResults streams each vet result from results as an event of the
// operation ee belongs to, then sends a completion event once results is
// closed. Events are published concurrently and can arrive out of order, so
// the completion event carries the outcome: it is an ERROR event when any
// vetter reported an error.
func (istio *Istio) streamVetResults(ee *meshes.EventsResponse, results <-chan *meshes.EventsResponse) {
	errCount := 0
	for msg := range results {
		msg.OperationId = ee.OperationId
		msg.Component = ee.Component
		msg.ComponentName = ee.ComponentName
		switch msg.EventType {
		case meshes.EventType_ERROR:
			errCount++
			istio.StreamErr(msg, ErrIstioVet(stderrors.New(msg.Details)))
		case meshes.EventType_WARN:
			istio.StreamWarn(msg, ErrIstioVet(stderrors.New(msg.Details)))
		default:
			istio.StreamInfo(msg)
		}
	}

	ee.Details = "Every vetter has reported"
	if errCount == 0 {
		ee.Summary = vetCompletedSummary
		istio.StreamInfo(ee)
		return
	}
	ee.Summary = fmt.Sprintf("%s with %d error(s)", vetCompletedSummary, errCount)
	istio.StreamErr(ee, ErrIstioVet(fmt.Errorf("%d vet result(s) reported an error", errCount)))
}
