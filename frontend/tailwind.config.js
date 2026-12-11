/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        cobalt: {
          DEFAULT: '#0009F2',
          dark: '#0007C8',
          light: '#3B44FF',
          muted: '#DCE0FF',
        },
        stone: {
          DEFAULT: '#EEECE9',
          card: '#FFFFFF',
          border: '#D6D3CD',
        },
        // Remap institutional semantic keys to the Brikken+Co Cobalt/Stone/Ink system across all views
        maroon: {
          DEFAULT: '#0009F2',
          dark: '#0007C8',
          light: '#3B44FF',
        },
        charcoal: {
          DEFAULT: '#0A0A0A',
          surface: '#141414',
          border: '#262626',
        },
        gold: {
          DEFAULT: '#0009F2',
          muted: '#9AA1FF',
        },
        'neutral-bg': '#EEECE9',
      },
      fontFamily: {
        sans: ['"Geist"', 'system-ui', 'sans-serif'],
        heading: ['"Geist"', 'system-ui', 'sans-serif'],
        mono: ['"Sometype Mono"', 'ui-monospace', 'SFMono-Regular', 'Menlo', 'monospace'],
        display: ['"Anton"', '"Geist"', 'sans-serif'],
        certificate: ['"Bonheur Royale"', 'cursive'],
      },
      animation: {
        'spin-slow': 'spin 42s linear infinite',
        'spin-reverse': 'spinReverse 56s linear infinite',
      },
      keyframes: {
        spinReverse: {
          from: { transform: 'rotate(360deg)' },
          to: { transform: 'rotate(0deg)' },
        },
      },
    },
  },
  plugins: [],
};
