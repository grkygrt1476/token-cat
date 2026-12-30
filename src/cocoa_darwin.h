#pragma once
#include <stdint.h>

// All places are in half points, counted from the upper left corner of the main screen, so that a picture's dot is one step.
typedef struct { int l, t, r, b; } tcBox;

void tcRun(void);
void tcQuit(void);
void tcPost(int msg, int arg);
void tcTimer(int id, int ms);

uintptr_t tcWindow(int kind);
void tcShow(uintptr_t win, const void *bgra, int w, int h, int x, int y);
void tcHide(uintptr_t win);
void tcReveal(uintptr_t win);
void tcFront(uintptr_t win);
void tcMove(uintptr_t win, int x, int y);
tcBox tcFrame(uintptr_t win);
void tcScreenOf(uintptr_t win, int byPoint, int x, int y, tcBox *all, tcBox *work);
void tcCursor(int *x, int *y);
void tcSizeCursor(int on);

void tcStatus(const void *bgra, int w, int h, const char *tip);
int tcDark(int bar);

uintptr_t tcMenu(void);
void tcMenuItem(uintptr_t menu, int id, const char *text, int on);
void tcMenuLine(uintptr_t menu);
uintptr_t tcMenuUnder(uintptr_t menu, const char *text);
int tcMenuPick(uintptr_t menu);
void tcMenuEnd(void);

int tcAsk(const char *title, const char *text, const char *yes, const char *no);
char *tcForm(const char *title, const char *yes, const char *no, const char *label1, const char *label2, const char *start1, const char *start2);
char *tcPaste(void);
int tcCopy(const char *text);
void tcOpen(const char *what, int text);

double tcTextWidth(const char *text, double px, int bold, double *high);
void tcTextDraw(const char *text, double px, int bold, void *gray, int w, int h);

void tcProcessor(uint64_t *idle, uint64_t *all);
void tcMemory(uint64_t *used, uint64_t *all);
double tcGraphics(void);
