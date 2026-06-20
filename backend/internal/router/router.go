// Package router 集中所有路由注册
package router

import (
	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/config"
	"github.com/YunBright/ClearTrade/backend/internal/handler"
	"github.com/YunBright/ClearTrade/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// New 构造 gin.Engine
func New(cfg *config.Config, h *handler.Registry, jwt *auth.Manager) *gin.Engine {
	if cfg.App.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Logger(), middleware.Recovery(), middleware.CORS(cfg.CORS))

	// 健康检查（无需鉴权，全路径）
	r.GET("/api/v1/healthz", h.Health.Healthz)
	r.GET("/api/v1/readyz", h.Health.Readyz)

	// ===== 公开路由 =====
	public := r.Group("/api/v1")
	{
		public.POST("/auth/login", h.Auth.Login)
	}

	// ===== 鉴权路由 =====
	authed := r.Group("/api/v1")
	authed.Use(middleware.Auth(jwt))
	{
		authed.POST("/auth/logout", h.Auth.Logout)
		authed.GET("/auth/me", h.Auth.Me)

		// 基础资料
		authed.GET("/regions", h.Region.List)
		authed.GET("/regions/options", h.Region.Options)
		authed.GET("/regions/tree", h.Region.Tree)
		authed.GET("/regions/:id", h.Region.Get)
		authed.POST("/regions", h.Region.Create)
		authed.PUT("/regions/:id", h.Region.Update)
		authed.DELETE("/regions/:id", h.Region.Delete)

		authed.GET("/branches", h.Branch.List)
		authed.GET("/branches/options", h.Branch.Options)
		authed.GET("/branches/:id", h.Branch.Get)
		authed.POST("/branches", h.Branch.Create)
		authed.PUT("/branches/:id", h.Branch.Update)
		authed.DELETE("/branches/:id", h.Branch.Delete)

		authed.GET("/employees", h.Employee.List)
		authed.GET("/employees/options", h.Employee.Options)
		authed.GET("/employees/:id", h.Employee.Get)
		authed.POST("/employees", h.Employee.Create)
		authed.PUT("/employees/:id", h.Employee.Update)
		authed.DELETE("/employees/:id", h.Employee.Delete)

		authed.GET("/product-categories", h.Category.List)
		authed.GET("/product-categories/options", h.Category.Options)
		authed.GET("/product-categories/tree", h.Category.Tree)
		authed.GET("/product-categories/:id", h.Category.Get)
		authed.POST("/product-categories", h.Category.Create)
		authed.PUT("/product-categories/:id", h.Category.Update)
		authed.DELETE("/product-categories/:id", h.Category.Delete)

		authed.GET("/units", h.Unit.List)
		authed.GET("/units/options", h.Unit.Options)
		authed.GET("/units/:id", h.Unit.Get)
		authed.POST("/units", h.Unit.Create)
		authed.PUT("/units/:id", h.Unit.Update)
		authed.DELETE("/units/:id", h.Unit.Delete)

		authed.GET("/warehouses", h.Warehouse.List)
		authed.GET("/warehouses/options", h.Warehouse.Options)
		authed.GET("/warehouses/:id", h.Warehouse.Get)
		authed.POST("/warehouses", h.Warehouse.Create)
		authed.PUT("/warehouses/:id", h.Warehouse.Update)
		authed.DELETE("/warehouses/:id", h.Warehouse.Delete)

		authed.GET("/products", h.Product.List)
		authed.GET("/products/options", h.Product.Options)
		authed.GET("/products/:id", h.Product.Get)
		authed.POST("/products", h.Product.Create)
		authed.PUT("/products/:id", h.Product.Update)
		authed.DELETE("/products/:id", h.Product.Delete)
		authed.GET("/products/:id/units", h.Product.ListUnits)
		authed.POST("/products/:id/units", h.Product.AddUnit)
		authed.PUT("/products/:id/units", h.Product.ReplaceUnits)
		authed.DELETE("/products/:id/units/:unitId", h.Product.RemoveUnit)

		authed.GET("/customers", h.Customer.List)
		authed.GET("/customers/options", h.Customer.Options)
		authed.GET("/customers/:id", h.Customer.Get)
		authed.POST("/customers", h.Customer.Create)
		authed.PUT("/customers/:id", h.Customer.Update)
		authed.DELETE("/customers/:id", h.Customer.Delete)

		authed.GET("/suppliers", h.Supplier.List)
		authed.GET("/suppliers/options", h.Supplier.Options)
		authed.GET("/suppliers/:id", h.Supplier.Get)
		authed.POST("/suppliers", h.Supplier.Create)
		authed.PUT("/suppliers/:id", h.Supplier.Update)
		authed.DELETE("/suppliers/:id", h.Supplier.Delete)

		// 单据
		authed.GET("/docs", h.Doc.List)
		authed.GET("/docs/options", h.Doc.Options)
		authed.GET("/docs/by-party/:partyType/:partyId", h.Doc.ListByParty)
		authed.GET("/docs/:id", h.Doc.Get)
		authed.POST("/docs", h.Doc.Create)
		authed.POST("/docs/:id/post", h.Doc.Post)
		authed.POST("/docs/:id/void", h.Doc.Void)

		// 收付款
		authed.GET("/receipts", h.Receipt.List)
		authed.GET("/receipts/:id", h.Receipt.Get)
		authed.POST("/receipts", h.Receipt.Create)
		authed.DELETE("/receipts/:id", h.Receipt.Delete)

		authed.GET("/payments", h.Payment.List)
		authed.GET("/payments/:id", h.Payment.Get)
		authed.POST("/payments", h.Payment.Create)
		authed.DELETE("/payments/:id", h.Payment.Delete)

		// 应收/应付
		authed.GET("/ar-ledger", h.Ledger.ListAR)
		authed.GET("/ap-ledger", h.Ledger.ListAP)

		// 报表
		authed.GET("/reports/customer-statement", h.Report.CustomerStatement)
		authed.GET("/reports/supplier-statement", h.Report.SupplierStatement)
		authed.GET("/reports/product-stock", h.Report.ProductStock)
		authed.GET("/reports/sales-by-customer", h.Report.SalesByCustomer)
		authed.GET("/reports/inventory-movements", h.Report.InventoryMovements)

		// 仪表盘
		authed.GET("/dashboard/summary", h.Report.DashboardSummary)

		// 工具 — 商品图提示词组织器
		ps := authed.Group("/tools/prompt-sets")
		{
			ps.GET("", h.PromptSet.List)
			ps.GET("/:id", h.PromptSet.Get)
			ps.POST("", h.PromptSet.Create)
			ps.PUT("/:id", h.PromptSet.Update)
			ps.DELETE("/:id", h.PromptSet.Delete)
		}
	}

	return r
}

// AttachDeps 注入健康检查依赖（避免 main 中的循环）
func AttachDeps(h *handler.HealthHandler, db *gorm.DB, rdb *redis.Client) {
	h.SetDeps(db, rdb)
}
