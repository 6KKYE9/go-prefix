# go-prefix

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

﻿给每一行加前缀和/或后缀。也能对文件批量改名（而不是处理文本内容）。

用法：
  cat 列表.txt | go-prefix -p 序号_ -s .txt
  cat 列表.txt | go-prefix -num                # 每行前加行号
  cat 列表.txt | go-prefix -num -pad 3         # 行号补零到 3 位：001、002
  cat 列表.txt | go-prefix -o out.txt          # 结果写到文件
  go-prefix -p bak_ -rename a.txt b.txt         # 把文件改成 bak_a.txt / bak_b.txt
  go-prefix -p bak_ -rename -dry a.txt          # 只预览要改成的名字，不真改

参数：
  -p 前缀     每行加的前缀
  -s 后缀     每行加的后缀
  -num        每行前面加行号（从 1 开始）
  -pad N      行号补零到 N 位宽，只和 -num 一起用
  -rename     把给出的文件加前缀/后缀改名，而不是处理文本
  -dry        rename 模式下只预览，不真正改名
  -o 文件     结果写到文件，不给就打到标准输出

测试：
  go test
