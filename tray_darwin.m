// 原生 macOS 菜单栏托盘实现。
//
// 不使用 energye/systray：它会在非主线程调用 [NSApp run] 并替换
// NSApplicationDelegate，导致 Wails 启动即闪退。这里只创建自己的
// NSStatusItem，不碰 NSApplication.sharedApplication.delegate。

#import <Cocoa/Cocoa.h>
#import <dispatch/dispatch.h>
#include "tray_darwin.h"

// Go 侧导出的回调（见 tray_darwin.go 的 //export）。
extern void chmlTrayOnReady(void);
extern void chmlTrayOnToggle(void);
extern void chmlTrayOnShow(void);
extern void chmlTrayOnToggleAutostart(void);
extern void chmlTrayOnQuit(void);

@interface ChmlTrayController : NSObject
@property (nonatomic, strong) NSData *iconData;
@property (nonatomic, strong) NSStatusItem *statusItem;
@property (nonatomic, strong) NSMenu *menu;
@property (nonatomic, strong) NSMenuItem *autostartItem;
- (instancetype)initWithIconData:(NSData *)iconData;
- (void)install;
- (void)setAutostartChecked:(BOOL)checked;
- (void)remove;
@end

@implementation ChmlTrayController

- (instancetype)initWithIconData:(NSData *)iconData {
    self = [super init];
    if (self) {
        _iconData = iconData;
    }
    return self;
}

- (void)install {
    NSStatusItem *item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
    self.statusItem = item;

    NSButton *button = item.button;
    if (button != nil) {
        button.target = self;
        button.action = @selector(handleStatusItemClick:);
        [button sendActionOn:(NSEventMaskLeftMouseUp | NSEventMaskRightMouseUp)];
        button.toolTip = @"CHMLFrp 测速";
        if (self.iconData.length > 0) {
            NSImage *image = [[NSImage alloc] initWithData:self.iconData];
            if (image != nil) {
                image.size = NSMakeSize(18.0, 18.0);
                image.template = NO;
                button.image = image;
                button.imagePosition = NSImageOnly;
            }
        }
    }

    NSMenu *menu = [[NSMenu alloc] initWithTitle:@""];
    menu.autoenablesItems = NO;

    NSMenuItem *showItem = [[NSMenuItem alloc] initWithTitle:@"显示主窗口"
                                                      action:@selector(handleShow:)
                                               keyEquivalent:@""];
    showItem.target = self;
    [menu addItem:showItem];

    NSMenuItem *autostartItem = [[NSMenuItem alloc] initWithTitle:@"开机自启"
                                                           action:@selector(handleToggleAutostart:)
                                                    keyEquivalent:@""];
    autostartItem.target = self;
    [menu addItem:autostartItem];
    self.autostartItem = autostartItem;

    [menu addItem:[NSMenuItem separatorItem]];

    NSMenuItem *quitItem = [[NSMenuItem alloc] initWithTitle:@"退出程序"
                                                      action:@selector(handleQuit:)
                                               keyEquivalent:@""];
    quitItem.target = self;
    [menu addItem:quitItem];

    self.menu = menu;

    chmlTrayOnReady();
}

- (void)setAutostartChecked:(BOOL)checked {
    if (self.autostartItem != nil) {
        self.autostartItem.state = checked ? NSControlStateValueOn : NSControlStateValueOff;
    }
}

- (void)popUpMenu {
    // 设置成 statusItem.menu 后 performClick 会弹出菜单而不是触发按钮 action。
    self.statusItem.menu = self.menu;
    [self.statusItem.button performClick:nil];
    self.statusItem.menu = nil;
}

- (void)handleStatusItemClick:(id)sender {
    NSEvent *event = [NSApp currentEvent];
    NSEventType type = event != nil ? event.type : NSEventTypeLeftMouseUp;
    BOOL controlClick = (type == NSEventTypeLeftMouseUp) &&
                        ((event.modifierFlags & NSEventModifierFlagControl) != 0);
    if (type == NSEventTypeRightMouseUp || controlClick) {
        [self popUpMenu];
        return;
    }
    chmlTrayOnToggle();
}

- (void)handleShow:(id)sender {
    chmlTrayOnShow();
}

- (void)handleToggleAutostart:(id)sender {
    chmlTrayOnToggleAutostart();
}

- (void)handleQuit:(id)sender {
    chmlTrayOnQuit();
}

- (void)remove {
    if (self.statusItem != nil) {
        [[NSStatusBar systemStatusBar] removeStatusItem:self.statusItem];
        self.statusItem = nil;
    }
    self.menu = nil;
    self.autostartItem = nil;
}

@end

static ChmlTrayController * __strong gTray = nil;

void chmlTrayStart(const char *iconBytes, int iconLength) {
    NSData *data = nil;
    if (iconBytes != NULL && iconLength > 0) {
        data = [NSData dataWithBytes:iconBytes length:(NSUInteger)iconLength];
    }
    dispatch_async(dispatch_get_main_queue(), ^{
        if (gTray != nil) {
            return;
        }
        gTray = [[ChmlTrayController alloc] initWithIconData:data];
        [gTray install];
    });
}

void chmlTraySetAutostartChecked(int checked) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (gTray != nil) {
            [gTray setAutostartChecked:(checked != 0)];
        }
    });
}

void chmlTrayQuit(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (gTray != nil) {
            [gTray remove];
            gTray = nil;
        }
    });
}

void chmlQuitApplication(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        // 与 Wails 的退出动作一致，但确保在主线程执行。
        [NSApp stop:nil];
        [NSApp abortModal];
        // stop: 只设置停止标志，投递一个空事件唤醒 run loop 让它尽快检查并退出。
        NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                            location:NSZeroPoint
                                       modifierFlags:0
                                           timestamp:0
                                        windowNumber:0
                                             context:nil
                                             subtype:0
                                               data1:0
                                               data2:0];
        [NSApp postEvent:event atStart:YES];
    });
}
