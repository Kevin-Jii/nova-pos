package v1

import "github.com/gogf/gf/v2/frame/g"

// HealthReq 对象存储连通性检查：列一下主 bucket 根目录，能返回即说明 RustFS 可达且凭据有效。
type HealthReq struct {
	g.Meta `path:"/api/v1/storage/health" tags:"对象存储" method:"get" summary:"RustFS 连通性检查"`
}

type HealthRes struct {
	Enabled bool   `json:"enabled"`
	Bucket  string `json:"bucket"`
	Objects int    `json:"objects" example:"0"`
}

// PresignUploadReq 申请预签名上传 URL。
type PresignUploadReq struct {
	g.Meta         `path:"/api/v1/storage/presign-upload" tags:"对象存储" method:"post" summary:"申请预签名上传URL"`
	ObjectName     string `json:"objectName" v:"required" dc:"对象路径，如 products/2026/xxx.png"`
	ContentType    string `json:"contentType" dc:"文件 MIME 类型，可空"`
	ExpiresSeconds int    `json:"expiresSeconds" dc:"URL 有效期（秒），默认 900，最大 3600"`
}

type PresignUploadRes struct {
	Bucket     string `json:"bucket"`
	ObjectName string `json:"objectName"`
	UploadURL  string `json:"uploadUrl"`
	PublicURL  string `json:"publicUrl"`
	ExpiresIn  int    `json:"expiresIn"`
}

// DeleteObjectReq 删除主 bucket 中的对象。
type DeleteObjectReq struct {
	g.Meta     `path:"/api/v1/storage/object" tags:"对象存储" method:"delete" summary:"删除对象"`
	ObjectName string `json:"objectName" v:"required"`
}

type DeleteObjectRes struct {
	ObjectName string `json:"objectName"`
	Deleted    bool   `json:"deleted"`
}
