/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        // Vestris + Ouro unified palette
        moss: {
          DEFAULT: '#62644E',
          dark: '#4D4F3D',
          light: '#7A7D62',
          muted: '#E7E8DF',
        },
        parchment: {
          DEFAULT: '#F2EFE5',
          card: '#FCFBF4',
          soft: '#EBE7DA',
          stone: '#DDDBD6',
        },
        vermilion: {
          DEFAULT: '#E8361E',
          dark: '#C72B15',
        },
        espresso: {
          DEFAULT: '#2B2927',
          muted: '#6B6761',
        },
        // Remap semantic brand keys across dashboards cleanly
        maroon: {
          DEFAULT: '#62644E',
          dark: '#4D4F3D',
          light: '#7A7D62',
        },
        charcoal: {
          DEFAULT: '#1A1918',
          surface: '#22211E',
          border: '#34322D',
        },
        gold: {
          DEFAULT: '#62644E',
          muted: '#A3A68B',
        },
        'neutral-bg': '#F2EFE5',
      },
      fontFamily: {
        sans: ['"Geist"', 'system-ui', 'sans-serif'],
        serif: ['"Instrument Serif"', 'Georgia', 'serif'],
        heading: ['"Instrument Serif"', 'Georgia', 'serif'],
        studio: ['"Space Grotesk"', '"Geist"', 'sans-serif'],
        mono: ['"Sometype Mono"', 'ui-monospace', 'SFMono-Regular', 'Menlo', 'monospace'],
        certificate: ['"Bonheur Royale"', 'cursive'],
      },
      animation: {
        'spin-slow': 'spin 44s linear infinite',
        'spin-reverse': 'spinReverse 58s linear infinite',
        marquee: 'ouroMarquee 28s linear infinite',
      },
      keyframes: {
        spinReverse: {
          from: { transform: 'rotate(360deg)' },
          to: { transform: 'rotate(0deg)' },
        },
        ouroMarquee: {
          '0%': { transform: 'translateX(0%)' },
          '100%': { transform: 'translateX(-50%)' },
        },
      },
    },
  },
  plugins: [],
};
