package v1

import "github.com/gogf/gf/v2/frame/g"

// StatusReq 查询芯烨云打印机状态：0-离线，1-在线正常，2-在线异常。
type StatusReq struct {
	g.Meta `path:"/api/v1/printer/status" tags:"云打印机" method:"get" summary:"查询芯烨云打印机状态"`
	Sn     string `json:"sn" v:"required" dc:"打印机编号 SN"`
}

type StatusRes struct {
	Configured bool        `json:"configured"`
	Sn         string      `json:"sn"`
	Code       int         `json:"code" dc:"芯烨云返回码，0 为成功"`
	Msg        string      `json:"msg"`
	Data       interface{} `json:"data,omitempty" dc:"状态值：0-离线 1-在线正常 2-在线异常"`
}
