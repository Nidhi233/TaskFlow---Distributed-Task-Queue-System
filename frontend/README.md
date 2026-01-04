# TaskFlow Frontend Dashboard

A React-based dashboard for monitoring and managing TaskFlow tasks.

## Setup

1. Install dependencies:
```bash
npm install
```

2. Start the development server:
```bash
npm run dev
```

3. Open your browser to `http://localhost:5173` (or the port shown in terminal)

## Features

- **Overview Tab**: Real-time metrics, statistics, and processing trends
- **Tasks Tab**: View and filter tasks by status, retry failed tasks
- **Create Tab**: Create new tasks with different types and priorities

## API Configuration

The dashboard connects to the TaskFlow API at `http://localhost:8080/api` by default.

To change the API URL, edit `src/App.jsx` and update the `API_URL` constant.

## Build for Production

```bash
npm run build
```

The built files will be in the `dist/` directory.
