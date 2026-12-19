#ifndef CHMLFRP_TRAY_DARWIN_H
#define CHMLFRP_TRAY_DARWIN_H

#ifdef __cplusplus
extern "C" {
#endif

// 创建 macOS 菜单栏图标（必须在主线程执行，内部会自动调度到主线程）。
void chmlTrayStart(const char *iconBytes, int iconLength);

// 更新「开机自启」菜单项的勾选状态。
void chmlTraySetAutostartChecked(int checked);

// 退出时移除菜单栏图标。
void chmlTrayQuit(void);

#ifdef __cplusplus
}
#endif

#endif // CHMLFRP_TRAY_DARWIN_H
