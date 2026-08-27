package quark

import (
	"github.com/OpenListTeam/OpenList/v4/internal/driver"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
)

type Addition struct {
	Cookie string `json:"cookie" required:"false" default:"" help:"官网扫码登录或手动粘贴Cookie"`
	driver.RootID
	OrderBy               string `json:"order_by" type:"select" options:"none,file_type,file_name,updated_at" default:"none"`
	OrderDirection        string `json:"order_direction" type:"select" options:"asc,desc" default:"asc"`
	UseTransCodingAddress bool   `json:"use_transcoding_address" help:"You can watch the transcoded video and support 302 redirection" required:"true" default:"false"`
	OnlyListVideoFile     bool   `json:"only_list_video_file" default:"false"`
	AdditionVersion       int
	// 扫码登录临时状态 (无需手动填写)
	ScanToken string `json:"scan_token" required:"false" default:"" help:"don't edit"`
	ScanReqID string `json:"scan_req_id" required:"false" default:"" help:"don't edit"`
	ScanJar   string `json:"scan_jar" required:"false" default:"" help:"don't edit"`
	ScanTime  int64  `json:"scan_time" required:"false" default:"0" help:"don't edit"`
	// 标记 cookie 是否来自扫码登录 (用于校验失败时自动重新扫码)
	ScanFrom bool `json:"scan_from" required:"false" default:"false" help:"don't edit"`
}

type Conf struct {
	ua      string
	referer string
	api     string
	pr      string
}

func init() {
	op.RegisterDriver(func() driver.Driver {
		return &QuarkOrUC{
			config: driver.Config{
				Name:              "Quark",
				DefaultRoot:       "0",
				NoOverwriteUpload: true,
			},
			conf: Conf{
				ua:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) quark-cloud-drive/2.5.20 Chrome/100.0.4896.160 Electron/18.3.5.4-b478491100 Safari/537.36 Channel/pckk_other_ch",
				referer: "https://pan.quark.cn",
				api:     "https://drive.quark.cn/1/clouddrive",
				pr:      "ucpro",
			},
		}
	})
	op.RegisterDriver(func() driver.Driver {
		return &QuarkOrUC{
			config: driver.Config{
				Name:              "UC",
				OnlyProxy:         true,
				DefaultRoot:       "0",
				NoOverwriteUpload: true,
			},
			conf: Conf{
				ua:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) uc-cloud-drive/2.5.20 Chrome/100.0.4896.160 Electron/18.3.5.4-b478491100 Safari/537.36 Channel/pckk_other_ch",
				referer: "https://drive.uc.cn",
				api:     "https://pc-api.uc.cn/1/clouddrive",
				pr:      "UCBrowser",
			},
		}
	})
}
