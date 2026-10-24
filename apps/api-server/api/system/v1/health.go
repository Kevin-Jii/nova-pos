package v1

import "github.com/gogf/gf/v2/frame/g"

type HealthReq struct {
	g.Meta `path:"/api/v1/health" tags:"System" method:"get" summary:"Service health"`
}

type HealthRes struct {
	Status  string `json:"status" example:"ok"`
	Service string `json:"service" example:"nova-pos-api"`
}
