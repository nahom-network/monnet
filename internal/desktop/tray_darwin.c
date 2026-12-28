#include <dispatch/dispatch.h>

extern void goMonnetTrayStart(void);

static void monnet_tray_start_callback(void *context) {
    (void)context;
    goMonnetTrayStart();
}

void monnet_tray_start_on_main(void) {
    dispatch_async_f(dispatch_get_main_queue(), NULL, monnet_tray_start_callback);
}
