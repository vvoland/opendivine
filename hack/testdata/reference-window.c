// SPDX-License-Identifier: GPL-3.0-only
// Solid colors make missing and repeated clicks distinguishable without game data.
#include <windows.h>

static LRESULT CALLBACK handle(HWND window, UINT msg, WPARAM key, LPARAM pos) {
    static int clicks;
    switch (msg) {
    case WM_LBUTTONUP:
        if (LOWORD(pos) == 512 && HIWORD(pos) == 538) {
            clicks++;
            InvalidateRect(window, NULL, FALSE);
        }
        return 0;
    case WM_KEYDOWN:
        if (key == VK_ESCAPE) {
            clicks = 0;
            InvalidateRect(window, NULL, FALSE);
        }
        return 0;
    case WM_PAINT: {
        PAINTSTRUCT paint;
        HDC dc = BeginPaint(window, &paint);
        COLORREF color = clicks == 0 ? RGB(0, 0, 180) : RGB(0, 180, 0);
        SetDCBrushColor(dc, clicks > 1 ? RGB(180, 0, 0) : color);
        FillRect(dc, &paint.rcPaint, GetStockObject(DC_BRUSH));
        EndPaint(window, &paint);
        return 0;
    }
    }
    return DefWindowProc(window, msg, key, pos);
}

int WINAPI WinMain(HINSTANCE app, HINSTANCE prev, LPSTR args, int show) {
    WNDCLASS c = {.lpfnWndProc = handle, .hInstance = app, .lpszClassName = "InputFixture"};
    if (!RegisterClass(&c) || !CreateWindow(c.lpszClassName, "Divinity", WS_VISIBLE | WS_POPUP,
            0, 0, 1024, 768, NULL, NULL, app, NULL)) {
        return 1;
    }
    MSG msg;
    while (GetMessage(&msg, NULL, 0, 0) > 0) {
        TranslateMessage(&msg);
        DispatchMessage(&msg);
    }
    return 0;
}
