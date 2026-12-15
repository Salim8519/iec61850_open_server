// Terminal colours (TERM-07). Dark high contrast is the default: the text and every ANSI colour
// but black (a background colour) are at least 10:1 on the background; the light theme at least
// 6.5:1. xterm's minimumContrastRatio also lifts any colour pair a program chooses.

export type TerminalThemeName = 'dark' | 'light';

export type Palette = {
  background: string; foreground: string; cursor: string; cursorAccent: string; selectionBackground: string;
  selectionForeground?: string;
  black: string; red: string; green: string; yellow: string; blue: string; magenta: string; cyan: string; white: string;
  brightBlack: string; brightRed: string; brightGreen: string; brightYellow: string; brightBlue: string;
  brightMagenta: string; brightCyan: string; brightWhite: string;
};

export const THEMES: Record<TerminalThemeName, Palette> = {
  dark: {
    background: '#0B0F14', foreground: '#E8EDF2', cursor: '#FFFFFF', cursorAccent: '#0B0F14', selectionBackground: '#2F5FA8',
    black: '#2A313B', red: '#FFA8A8', green: '#8EF0A8', yellow: '#F5E07A', blue: '#A9C8FF', magenta: '#F0B0F5',
    cyan: '#8CE8F0', white: '#F2F5F8', brightBlack: '#B8C0CA', brightRed: '#FFC0C0', brightGreen: '#B4F7C4',
    brightYellow: '#FFF0A0', brightBlue: '#C6DAFF', brightMagenta: '#F7CCFA', brightCyan: '#B6F2F7', brightWhite: '#FFFFFF',
  },
  light: {
    background: '#FFFFFF', foreground: '#0F172A', cursor: '#0F172A', cursorAccent: '#FFFFFF', selectionBackground: '#BFD3F5',
    black: '#0F172A', red: '#A3121C', green: '#14632F', yellow: '#6B4E00', blue: '#1D3F9E', magenta: '#7A1F86',
    cyan: '#0B5563', white: '#374151', brightBlack: '#3F4651', brightRed: '#8B0F17', brightGreen: '#0F5226',
    brightYellow: '#5A4100', brightBlue: '#17337F', brightMagenta: '#661A70', brightCyan: '#094652', brightWhite: '#111827',
  },
};

/** The contrast floor each theme promises for text colours on its background. */
export const CONTRAST_FLOOR: Record<TerminalThemeName, number> = { dark: 10, light: 6.5 };

/** Text colours checked against the floor: everything but black and the selection and cursor accent. */
export const TEXT_COLOURS = ['foreground', 'cursor', 'red', 'green', 'yellow', 'blue', 'magenta', 'cyan', 'white',
  'brightBlack', 'brightRed', 'brightGreen', 'brightYellow', 'brightBlue', 'brightMagenta', 'brightCyan', 'brightWhite'] as const;

const channel = (value: number) => {
  const c = value / 255;
  return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
};

/** WCAG relative luminance of #RRGGBB. */
export function luminance(hex: string): number {
  const n = parseInt(hex.slice(1), 16);
  return 0.2126 * channel(n >> 16) + 0.7152 * channel((n >> 8) & 255) + 0.0722 * channel(n & 255);
}

export function contrast(a: string, b: string): number {
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (high + 0.05) / (low + 0.05);
}

/** Forced colours (Windows high contrast): the system's own pair, no ANSI colours. */
export function forcedPalette(base: Palette, canvas: string, text: string): Palette {
  const plain = Object.fromEntries(Object.keys(base).map(key => [key, text])) as Palette;
  return { ...plain, background: canvas, cursorAccent: canvas, selectionBackground: text, selectionForeground: canvas, black: canvas };
}
