package disks

import "regexp"

type Provider struct {
	Code    string   `json:"code"`
	Name    string   `json:"name"`
	Regions []Region `json:"regions"`
}

type Region struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
}

const Local = "local"

var providers = []Provider{
	{"oss", "阿里云 OSS", []Region{
		{"cn-hangzhou", "华东 · 杭州", "https://s3.oss-cn-hangzhou.aliyuncs.com"},
		{"cn-shanghai", "华东 · 上海", "https://s3.oss-cn-shanghai.aliyuncs.com"},
		{"cn-beijing", "华北 · 北京", "https://s3.oss-cn-beijing.aliyuncs.com"},
	}},
	{"cos", "腾讯云 COS", []Region{
		{"ap-guangzhou", "华南 · 广州", "https://cos.ap-guangzhou.myqcloud.com"},
		{"ap-shanghai", "华东 · 上海", "https://cos.ap-shanghai.myqcloud.com"},
		{"ap-beijing", "华北 · 北京", "https://cos.ap-beijing.myqcloud.com"},
	}},
	{"kodo", "七牛云 Kodo", []Region{
		{"cn-east-1", "华东 · 浙江", "https://s3.cn-east-1.qiniucs.com"},
		{"cn-south-1", "华南 · 广东", "https://s3.cn-south-1.qiniucs.com"},
		{"cn-north-1", "华北 · 河北", "https://s3.cn-north-1.qiniucs.com"},
	}},
}

func Providers() []Provider {
	return append([]Provider{{Local, "本地存储", []Region{}}}, providers...)
}

var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
var cosSuffix = regexp.MustCompile(`-[0-9]+$`)

func Endpoint(provider, region, bucket string) string {
	if !bucketName.MatchString(bucket) || (provider == "cos" && !cosSuffix.MatchString(bucket)) {
		return ""
	}
	for _, p := range providers {
		if p.Code != provider {
			continue
		}
		for _, r := range p.Regions {
			if r.Code == region {
				return r.Endpoint
			}
		}
	}
	return ""
}
