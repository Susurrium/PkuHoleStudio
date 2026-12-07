# 上游树洞接口字段笔记

本文记录 PkuHoleStudio 客户端实际调用的北大树洞上游端点与典型响应结构，**并非官方 API 规范**，也不是 Studio 自身的 `/api/v1` 接口文档（Studio 接口请查阅 [Studio HTTP API v1 参考](api-v1.md)）。

> **隐私与安全约束**：以下所有 ID、姓名、课程、教师、时间戳、消息与成绩样例均为**完全虚构的示例**。严禁在仓库或文档中提交真实 Cookie、Token、密码、验证码、归档、数据库文件、真实树洞正文、真实课表或真实成绩。

## 1. 消息通知

```text
GET  https://treehole.pku.edu.cn/chapi/api/v3/message/un_read?message_type=int_msg
GET  https://treehole.pku.edu.cn/chapi/api/v3/message/un_read?message_type=sys_msg
GET  https://treehole.pku.edu.cn/chapi/api/v3/message/index?page=1&limit=10&message_type=int_msg
GET  https://treehole.pku.edu.cn/chapi/api/v3/message/index?page=1&limit=10&message_type=sys_msg
POST https://treehole.pku.edu.cn/chapi/api/v3/message/setIntMsgReadByID
POST https://treehole.pku.edu.cn/chapi/api/v3/message/set_read
```

请求体示例：

```json
{"id": 9000001}
```

```json
{"message_type": "sys_msg"}
```

## 2. 帖子与评论

```text
GET  https://treehole.pku.edu.cn/chapi/api/v3/hole/list_comments
GET  https://treehole.pku.edu.cn/chapi/api/v3/hole/one
GET  https://treehole.pku.edu.cn/chapi/api/v3/hole/get
GET  https://treehole.pku.edu.cn/chapi/api/v3/comment/list
POST https://treehole.pku.edu.cn/chapi/api/v3/hole/attention
POST https://treehole.pku.edu.cn/chapi/api/v3/hole/praise
POST https://treehole.pku.edu.cn/chapi/api/v3/hole_draft/add
POST https://treehole.pku.edu.cn/chapi/api/v3/hole/post
POST https://treehole.pku.edu.cn/chapi/api/v3/comment/post
```

常用查询参数：

- `pid`：帖子 ID。
- `page`、`limit`：页码与每页数量。
- `comment_limit`：随帖子一并返回的评论预览条数。
- `keyword`：关键词搜索文本。
- `label`：上游标签 ID。
- `is_follow`：关注列表筛选标志。
- `kind`：`0` 表示普通洞，`1` 表示悬赏洞。
- `sort`：评论排序方式。

虚构帖子响应结构：

```json
{
  "pid": 9000001,
  "text": "示例树洞正文",
  "type": "text",
  "timestamp": 1780000000,
  "reply": 2,
  "likenum": 3,
  "praise_num": 4,
  "is_follow": 0,
  "is_praise": 0,
  "kind": 0,
  "media_ids": "",
  "tags_ids": "",
  "tags_info": [],
  "identity_info": []
}
```

关键字段说明：

- **`likenum` 是关注数，`praise_num` 是点赞数**，前端与本地查询不可混淆。
- `is_follow` 与 `is_praise` 反映当前登录账号的交互状态。
- `tag` 与 `label` 不可互换；现行客户端使用 `label` 及标签集合字段。
- `tags_info`、`identity_info`、`quote`、`image_size` 等字段在不同响应中可能表现为**空数组或对象**，解码器必须同时容忍两种形态。

虚构评论响应结构：

```json
{
  "cid": 9100001,
  "pid": 9000001,
  "text": "示例评论",
  "timestamp": 1780000100,
  "name_tag": "洞主",
  "media_ids": "",
  "quote": [],
  "is_author": 0,
  "is_lz": 1
}
```

## 3. 媒体与标签树

```text
GET  https://treehole.pku.edu.cn/chapi/api/v3/media/getThumbnail
GET  https://treehole.pku.edu.cn/chapi/api/v3/media/getImageBinary
POST https://treehole.pku.edu.cn/chapi/api/v3/media/uploadImage
GET  https://treehole.pku.edu.cn/chapi/api/v3/tags/tree
```

图片上传采用 multipart 表单。切勿在仓库或文档中记录真实上传返回或存储路径。

## 4. 课表

```text
GET https://treehole.pku.edu.cn/chapi/api/course/table
```

虚构响应结构：

```json
{
  "code": 20000,
  "data": {
    "kb": [
      {
        "timeNum": "第一节",
        "mon": {
          "courseName": "示例课程（教师：示例教师；1-16 周）",
          "parity": "",
          "sty": "background-color: aquamarine"
        }
      }
    ],
    "remark": ""
  },
  "message": "success",
  "success": true,
  "timestamp": 0
}
```

## 5. 成绩

```text
GET https://treehole.pku.edu.cn/chapi/api/course/score_v2
```

虚构响应结构：

```json
{
  "code": 20000,
  "data": {
    "score": {
      "success": true,
      "xslb": "bks",
      "jbxx": {
        "xh": "0000000000",
        "xm": "示例学生",
        "xsmc": "示例学院",
        "xsyw": "Example School",
        "zymc": "示例专业",
        "zyywmc": "Example Major",
        "grade": "2025",
        "zxnj": "2025",
        "xjzt": "在校生"
      },
      "cjxx": [
        {
          "xnd": "25-26",
          "xq": "1",
          "kch": "EXAMPLE001",
          "kcmc": "示例课程",
          "ywmc": "Example Course",
          "xf": "3",
          "xqcj": "95",
          "cjjlfs": "百分制",
          "kclbmc": "任选",
          "skjsxm": "示例教师"
        }
      ]
    }
  },
  "message": "success",
  "success": true,
  "timestamp": 0
}
```
