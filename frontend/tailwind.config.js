/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        lumin: {
          primary: '#6366f1',
          'primary-hover': '#4f46e5',
          accent: '#f59e0b',
        },
        bg: {
          primary: '#0f1117',
          secondary: '#1a1d2e',
          elevated: '#242840',
        }
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'Fira Code', 'monospace'],
      },
    },
  },
  plugins: [],
}
