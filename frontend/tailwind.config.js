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
          bg: '#0B111A',
          panel: '#121C24',
          card: '#131E29',
          border: 'rgba(186, 230, 253, 0.15)',
          gold: '#F59E0B',
          amber: '#FBBF24',
          muted: '#94A3B8'
        },
        holiday: {
          midnight: '#0B111A',
          pine: '#121C24',
          glass: 'rgba(15, 23, 42, 0.75)',
          crimson: '#DC2626',
          evergreen: '#15803D',
          gold: '#F59E0B',
          frost: '#F8FAFC'
        }
      }
    }
  },
  plugins: []
}
