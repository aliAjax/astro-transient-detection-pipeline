package adapter

import jd "github.com/enterprise-labs/fits-transient-pipeline/internal/job/domain"

func Progress(job jd.Job) int {
	switch job.Status {
	case jd.Pending:
		return 0
	case jd.Running:
		if job.Checkpoint == "detected" {
			return 75
		}
		return 25
	case jd.Succeeded:
		return 100
	case jd.Failed, jd.Cancelled:
		return 100
	}
	return 0
}
