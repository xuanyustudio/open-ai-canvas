# OhMyBB Video Workbench

Base URL 填 `https://workbench.ohmybb.xyz/api`（不要带 `/v1`）。

- 创建：`POST /v1/videos`
- 查询：`GET /v1/videos/{id}`
- 模型 ID 原样透传（如 `wb-seedance-2-fast`、`seedance-2.0-mini`）。

## 短剧参考图编号

本协议 create body 使用顶层 `images` 字符串数组。短剧多图编号规则：

- `videoReferences.layout`: `images`
- `videoReferences.token`: `参考图{n}`

未声明时，挂参考图的分镜会在出片前报「未声明参考图编号规则」。
