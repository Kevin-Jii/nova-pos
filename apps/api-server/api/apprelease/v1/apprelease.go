package v1

import "github.com/gogf/gf/v2/frame/g"

// PresignReleaseUploadReq 平台超管申请桌面更新包上传地址（直传文件服务）。
type PresignReleaseUploadReq struct {
	g.Meta   `path:"/platform/app-releases/presign" tags:"平台版本发布" method:"post" summary:"申请更新包上传地址"`
	FileName string `json:"fileName" v:"required|length:1,255" dc:"更新包文件名"`
}

type PresignReleaseUploadRes struct {
	ObjectName string `json:"objectName"`
	UploadURL  string `json:"uploadUrl"`
	PublicURL  string `json:"publicUrl"`
	ExpiresIn  int    `json:"expiresIn"`
}

// CreateReleaseReq 发布桌面新版本：版本号后端自动生成，说明支持 Markdown。
type CreateReleaseReq struct {
	g.Meta       `path:"/platform/app-releases" tags:"平台版本发布" method:"post" summary:"发布桌面新版本"`
	ObjectName   string `json:"objectName" v:"required|length:1,512"`
	DownloadURL  string `json:"downloadUrl" v:"required|length:1,1024"`
	FileName     string `json:"fileName" v:"required|length:1,255"`
	FileSize     int64  `json:"fileSize" v:"min:0"`
	ReleaseNotes string `json:"releaseNotes" v:"length:0,20000" dc:"版本说明，支持 Markdown"`
}

type ReleaseRes struct {
	ID           string `json:"id"`
	Version      string `json:"version"`
	ObjectName   string `json:"objectName"`
	DownloadURL  string `json:"downloadUrl"`
	FileName     string `json:"fileName"`
	FileSize     int64  `json:"fileSize"`
	ReleaseNotes string `json:"releaseNotes"`
	CreatedBy    string `json:"createdBy"`
	CreatedAt    string `json:"createdAt"`
}

// ListReleasesReq 查询桌面版本发布历史。
type ListReleasesReq struct {
	g.Meta `path:"/platform/app-releases" tags:"平台版本发布" method:"get" summary:"桌面版本发布历史"`
}

type ListReleasesRes struct {
	Items []ReleaseRes `json:"items"`
}
