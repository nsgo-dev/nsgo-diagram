---
title: 平台
description: 公式和图表在各平台上的运行方式和差别。
group: 参考
order: 30
---

公式和图表用同一份代码在下列平台上运行。

| 平台 | 运行方式 | CI 检查 |
| --- | --- | --- |
| macOS、Windows、Linux | 在应用中 | 在 macOS 上测试 |
| iOS、iPadOS、Android | 在应用中 | vet 检查 |
| watchOS | 在应用中 | vet 检查 |
| Web | 图表在页面中，公式在 Web Worker 中 | 在 Chrome 中测试 |
| 鸿蒙、微信小程序 | 在应用的 WebAssembly 实例中 | vet 检查 |

“vet 检查”表示会为该平台检查代码，但不在上面运行测试。

## 字体加载期间

第一次显示公式时，数学字体在后台加载。加载完成之前，公式是一个字符大小的空方块。图表使用平台字体，无需加载。

## 在 Web 上

公式在 Web Worker 中排版，所以加载字体时页面仍能及时响应。

- nsgo 工具把 `nsgo-worker.js` 写在应用旁边，请与其他文件一起发布。
- Worker 复用页面已编译的 WebAssembly，不会重新下载。
- 页面从其他源加载应用时，用 `Blob` 启动 Worker，页面的内容安全策略要在 `worker-src` 中允许 `blob:`。
- 无法启动 Worker 时，公式在页面中排版。

## 平台差别

| 功能 | 可用范围 |
| --- | --- |
| 图表的提示 | 桌面，指针停留在元素上时 |
| 把公式复制为 MathML 和 TeX 源码 | 能写入纯文本以外内容的平台；其他平台复制得到源码 |
