蜂元智能LDAR 体验版（64 位 Windows 10 / 11，不用安装）

怎么用
  1. 先把整个压缩包解压到一个文件夹。不要在压缩包里直接双击。
  2. 双击“双击开始体验.cmd”。第一次约需 1 分钟准备数据库和演示数据，好了会自动打开浏览器。
  3. 用黑色窗口里显示的账号和密码登录。
  4. 看完直接关掉黑色窗口。下次双击接着用，数据还在。

Windows 弹出“已保护你的电脑”
  程序没有购买代码签名证书，所以会有这个提示。点“更多信息”，再点“仍要运行”。
  想先核对文件：发布页的 SHA256SUMS 里有压缩包的校验值。

说明
  · 演示企业、人员和检测记录都是虚构的。
  · 只在本机运行，局域网里的其他电脑连不上，也不向外发送数据。
  · 所有数据在 trial-data 文件夹里。不要了就关掉窗口，删掉整个文件夹，不用卸载。
  · 想连手机端一起试：在这个文件夹打开命令行，运行 smartldar.exe trial -lan，按窗口里显示的地址填写。
    Windows 防火墙询问时选“允许”。
  · 体验版不能当正式系统用。正式安装见部署手册：
    https://github.com/HoneyMeta/SmartLDAR/blob/main/docs/deploy-guide.md

许可
  蜂元智能LDAR 按 AGPL-3.0 开源，源代码：https://github.com/HoneyMeta/SmartLDAR
  pgsql 文件夹里是 PostgreSQL 数据库和它用到的程序库，许可证见 licenses 文件夹。

---------------------------------------------------------------------------------------------

SmartLDAR trial (64-bit Windows 10 / 11, nothing to install)

  1. Extract the whole zip file into a folder.
  2. Double-click the .cmd file. The first start takes about a minute, then the browser opens.
  3. Sign in with the account and password shown in the black window. EN in the top bar switches to English.
  4. Close the black window when you are done. To remove the trial, delete the folder.

If Windows says it protected your PC, choose "More info", then "Run anyway": the program is not code-signed.
The demo enterprise and all its records are fictional. The trial is not meant for production use.
