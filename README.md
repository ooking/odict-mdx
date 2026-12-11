# odict-mdx

从 oDict 数据库导出 UTF-8、zlib 压缩的 MDict 2.0 文字词典。以启用词条的英文词头为索引，正文包含音标、中文释义和考试标签。

## 数据来源

发行词典的部分词条数据来自 [ECDICT](https://github.com/skywind3000/ECDICT)，采用 MIT 许可证。发行包随附上游的版权声明与[许可证全文](LICENSE-ECDICT.txt)。

## 安装

在本目录运行，需要 macOS 或 Linux、Go 1.25+ 和 Python 3。

```sh
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements.txt
go build -o odict-mdx .
cp -n .env.example .env
chmod 600 .env
```

## 数据库配置

在本项目的 `.env` 中将 `ODICT_MDX_DATABASE_URL` 设为词库的数据库连接地址。可选的 `ODICT_MDX_DATABASE_NAME` 用于核对目标库名。工具默认读取当前目录的 `.env`，也可用 `-env 路径` 指定文件。非空的同名环境变量优先，仅使用环境变量时可省略配置文件。

### 从 ECDICT 准备词库

本仓库未附原始词库。要自行生成 MDX，请从 [ECDICT](https://github.com/skywind3000/ECDICT) 下载 `ecdict.csv`，自行在数据库的 `public` 下建立三张表并导入数据。

| 表 | 字段与导入方式 |
| --- | --- |
| `entries`（词条） | 为每条记录生成整数主键 `entry_id`。文本列 `word`、`phonetic`、`translation` 分别取自 CSV 的同名列。`word_key` 可填小写词头。整数列 `bnc_rank` 取自 `bnc`，无排名时填 `NULL`。将要导出的词条的布尔列 `is_active` 设为 `true`。 |
| `tags`（考试标签） | 将 CSV 的 `tag` 按空格拆分，每个不同的代码存一行，例如 `cet4`。生成整数主键 `tag_id`，文本列 `code` 存代码，文本列 `name` 可存显示名称或填 `NULL`。 |
| `entry_tags`（词条与标签的关联） | 每个词条与标签的组合存一行，使用 `entry_id` 和 `tag_id` 分别关联前两张表，以两列组合作为主键。无标签的词条无需关联记录。 |

导入完成后，给导出账号授予三张表的查询权限。按上文配置连接，运行 `./odict-mdx sync` 即可生成 `dist/ODict.mdx`。

## 导出范围

`sample` 和 `sync` 共用同一规则。导出器以只读方式筛选已启用词条，跳过中文释义为空或仅含空白的词条，以及 [excluded-words.json](excluded-words.json) 中的词头。入选词条保留完整释义，包括带中文方括号标签的义项。小样在筛选后取样。

清单是一个 JSON 对象，键为数据库中的完整词头（区分大小写），值为已核实的排除原因。源库修正释义后，可移除对应清单项并重新同步。每次导出从项目目录读取清单，更新清单无需编译。清单缺失或格式错误时导出会报错。

## 导出与更新

```sh
./odict-mdx sample -limit 100
./odict-mdx sync
```

第一条按 BNC 排名取样，生成 `dist/ODict.sample.mdx`。第二条手动生成或更新 `dist/ODict.mdx`。两种文件的 MDX 标题均为「oDict 英汉词典」。词库有变更后再次执行第二条即可。可用 `-dir` 指定输出目录。默认使用当前目录的 `.venv/bin/mdict`，可用 `-packer` 指定其他安装路径。

## 发布词典到 GitHub Release

用 `gh auth login` 登录有目标仓库发布权限的账号。词典构建完成后，在项目根目录运行以下命令，将仓库名和版本标签替换为实际值。

```sh
./release.sh OWNER/REPO v1.0.0
```

脚本使用 `zip` 将 `dist/ODict.mdx`、`dist/ODict.css` 和 `LICENSE-ECDICT.txt` 打包为 `ODict.zip`，并上传到该版本的 Release。下载后解压到同一目录，用词典阅读器打开 `ODict.mdx`。每次发布使用新的版本号。如果标签尚不存在，GitHub 会在目标仓库默认分支的最新提交上创建标签。

## 同步行为

每次运行从同一个数据库只读事务快照按稳定顺序导出，流式写入临时源文件。SHA-256 覆盖词典标题、词头和最终 HTML，因此关联表单独变动、停用、删除或排版变化均可触发更新。源内容和现有 MDX 的摘要均匹配时，输出 `unchanged`；否则重新打包，在同一文件系统内原子替换 MDX。词库在导出期间提交的新改动由下次同步纳入。

保留输出旁边的 `.sha256` 可跳过无变化的打包。缺失摘要或文件损坏时，下次运行会重新生成。文件锁防止同时写同一输出。空词库或打包失败会报错并保留上一版。扫描需要读取全部启用词条，重新打包时需要为临时词条文本和新 MDX 预留磁盘空间。将 MDX 和同目录的 `ODict.css` 一起交给阅读器。

## 自定义词条排版

编辑 `styles/ODict.css`，或通过 `-css path/to/theme.css` 指定自己的样式。两个导出命令都会将选定的文件发布为 `ODict.css`。同目录的小样和全量共用样式，多个主题可分别放在不同的 `-dir` 下。仅调整 CSS 时，可直接将样式文件复制到词典旁，也可重新执行导出命令同步样式。直接编辑 dist 内的 CSS 会在下次导出时被源文件覆盖。
