# odict-mdx

从 oDict 数据库导出 UTF-8、zlib 压缩的 MDict 2.0 文字词典。以启用词条的英文词头为索引，正文包含音标、中文释义、标签和匹配的词根。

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

仓库提供导出器源码。运行时需自行准备结构兼容的数据库，并授予连接账号相应表的查询权限。词典数据的使用和分发取决于数据源的许可。

| 表 | 查询使用的列 |
| --- | --- |
| `public.entries` | `entry_id`、`is_active`、`bnc_rank`、`word`、`phonetic`、`translation`，查询词根时还需 `word_key` |
| `public.entry_tags` | `entry_id`、`tag_id` |
| `public.tags` | `tag_id`、`code`、`name` |
| `public.word_roots`（可选） | `root_id`、`root`、`meaning_zh`、例词数组 `examples`，可选英文释义 `meaning_en` |

[entries.sql](entries.sql) 是词条和标签的主查询。[roots.sql](roots.sql) 在词根表存在时补充词根查询。两个文件都会在编译时嵌入程序。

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

## 词根

存在 `public.word_roots` 时，导出器按标准词头与词根例词精确匹配。匹配结果按词根在词头中的位置排序，最多显示八个义项。每个义项优先使用中文短释义，缺少中文时使用英文，仅列出原顺序中排除当前词后的前三个例词。词根表尚未安装的词库可照常导出。显示内容参与同步摘要。

词根区块使用 `.odict-roots`，列表、词根和例词分别使用 `.odict-root-list`、`.odict-root` 和 `.odict-root-example`。
