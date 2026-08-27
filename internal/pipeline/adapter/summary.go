package adapter

import (
	"fmt"
	pd "github.com/enterprise-labs/fits-transient-pipeline/internal/pipeline/domain"
)

func Summary(r pd.ProcessResult) string {
	return fmt.Sprintf("exposure=%s reference=%s sources=%d candidates=%d background_cells=%d", r.Exposure.ID, r.ReferenceID, r.Sources, r.Candidates, r.BackgroundCells)
}
