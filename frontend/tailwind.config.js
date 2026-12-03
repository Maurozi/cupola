/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{vue,js,ts}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['Inter', 'sans-serif']
      },
      colors: {
        garage: {
          bg: '#0b0b0c',
          panel: '#111113',
          card: '#141417',
          border: '#222226',
          gold: '#e4e4e7',
          amber: '#ffffff',
          muted: '#8a8a93'
        }
      }
    }
  },
  plugins: []
}
