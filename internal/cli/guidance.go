package cli

import "fmt"

func renderSSHConfigHint(streams IO, opts options) {
	fmt.Fprintln(streams.Out, localized(opts.Language,
		"Tunlite skips ~/.ssh/config. Use user@hostname or user@IP and specify -p, -i or -J as needed.",
		"Tunlite 不读取 ~/.ssh/config。请填写 用户名@主机名 或 用户名@IP，按需指定 -p、-i 或 -J。"))
}

func renderLifecycleError(streams IO, opts options, operation string, result serviceItemResult) {
	name := result.Connection
	message := result.Error.Message
	switch {
	case result.stoppedSystem:
		message = fmt.Sprintf(localized(opts.Language,
			"System connection is stopped. To start with autostart, run tunlite enable %s",
			"系统范围连接已停止。启动并开启自动启动请执行 tunlite enable %s"), name)
	case result.Error.Code == "system_scope_requires_enable":
		message = fmt.Sprintf(localized(opts.Language,
			"System scope does not support temporary runs. Use tunlite enable %[1]s to start with autostart or tunlite disable %[1]s to stop and turn off autostart.",
			"系统范围不支持临时运行。启动并开启自动启动请执行 tunlite enable %[1]s，停止并关闭自动启动请执行 tunlite disable %[1]s。"), name)
	case operation == "stop" && result.Error.Code == "persistent_connection":
		message = fmt.Sprintf(localized(opts.Language,
			"Autostart is enabled. To stop and turn off autostart, run tunlite disable %s",
			"已开启自动启动。要停止连接并关闭自动启动，请执行 tunlite disable %s"), name)
	case operation == "disable" && result.Error.Code == "background_connection":
		message = fmt.Sprintf(localized(opts.Language,
			"This temporary connection has no autostart. To stop it, run tunlite stop %s",
			"临时后台连接未开启自动启动。要停止连接，请执行 tunlite stop %s"), name)
	case operation == "restart" && result.Error.Code == "connection_stopped":
		message = fmt.Sprintf(localized(opts.Language,
			"Already stopped. Run tunlite start %[1]s for this session or tunlite enable %[1]s for autostart.",
			"连接已停止。临时启动请执行 tunlite start %[1]s，开启自动启动请执行 tunlite enable %[1]s。"), name)
	case operation == "start" && result.Error.Code == "persistent_connection":
		message = fmt.Sprintf(localized(opts.Language,
			"Autostart is already enabled. Check this connection with tunlite status %s",
			"已开启自动启动。请执行 tunlite status %s 查看连接状态。"), name)
	}
	fmt.Fprintf(streams.Err, localized(opts.Language, "%s: failed: %s\n", "%s：操作失败：%s\n"), name, message)
}
