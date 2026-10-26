package routes

import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Setup all route modules
		SetupAuthRoutes(v1)
		SetupUserRoutes(v1)
		SetupBranchRoutes(v1)
		SetupMenuRoutes(v1)
		SetupRoleRoutes(v1)
		SetupApprovalRoutes(v1)
		SetupHomebaseRoutes(v1)
		SetupCustomApprovalRoutes(v1)
		SetupMutationRoutes(v1)
		SetupProcurementRoutes(v1)
		SetupStockOpnameRoutes(v1)
		SetupTransactionHeaderRoutes(v1)
		SetupAssetCategoryRoutes(v1)
		SetupAssetHistoryRoutes(v1)
		SetupAssetMasterRoutes(v1)
		SetupDepreciationRoutes(v1)
		SetupDisposalRoutes(v1)
		SetupProcurementFlowRoutes(v1)
		SetupAttachmentRoutes(v1)
		SetupMutationFlowRoutes(v1)
		SetupDisposalFlowRoutes(v1)
		SetupDisposalAgreementRoutes(v1)
		SetupEmailRoutes(v1)
		SetupNotificationRoutes(v1)
		SetupHandoverRoutes(v1)
		SetupStockOpnameFlowRoutes(v1)
		SetupReportRoutes(v1)
		SetupDashboardRoutes(v1)
		SetupAppReleaseRoutes(v1)
	}

	// Health check endpoint (no auth required)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})
}
