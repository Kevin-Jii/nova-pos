package v1

import "github.com/gogf/gf/v2/frame/g"

type HealthReq struct {
	g.Meta `path:"/api/v1/health" tags:"系统" method:"get" summary:"服务健康状态"`
}

type HealthRes struct {
	Status  string `json:"status" example:"ok"`
	Service string `json:"service" example:"nova-pos-api"`
}
