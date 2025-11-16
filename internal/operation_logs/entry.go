package operationlogs

import (
	"beans/admin/internal/dao"
	"beans/admin/internal/model/model_core"
)

var OperationLogsWorker *Worker

func Init(dbWrapper *dao.DbWrapper) {
	OperationLogsWorker = NewWorker(dbWrapper.GetDB(), DefaultWorkerConfig())
}

func Start() {
	if OperationLogsWorker != nil {
		OperationLogsWorker.Start(1)
	}
}

func Stop() {
	if OperationLogsWorker != nil {
		OperationLogsWorker.Stop()
	}
}

func AddLogEvent(log *model_core.CoreOperationLogs) {
	if OperationLogsWorker != nil {
		OperationLogsWorker.AddLogEvent(log)
	}
}
