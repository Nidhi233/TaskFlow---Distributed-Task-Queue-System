import { useState, useEffect } from 'react';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';
import './App.css';

const API_URL = 'http://localhost:8080/api';

function App() {
  const [metrics, setMetrics] = useState(null);
  const [stats, setStats] = useState(null);
  const [tasks, setTasks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState('overview');
  const [filter, setFilter] = useState('ALL');
  const [metricsHistory, setMetricsHistory] = useState([]);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 3000);
    return () => clearInterval(interval);
  }, []);

  const fetchData = async () => {
    try {
      const [metricsRes, statsRes, tasksRes] = await Promise.all([
        fetch(`${API_URL}/metrics`).then(r => r.json()),
        fetch(`${API_URL}/stats`).then(r => r.json()),
        fetch(`${API_URL}/tasks?limit=50`).then(r => r.json())
      ]);

      setMetrics(metricsRes);
      setStats(statsRes);
      setTasks(tasksRes.tasks || []);

      setMetricsHistory(prev => {
        const newPoint = {
          time: new Date().toLocaleTimeString(),
          success: metricsRes.tasks_succeeded || 0,
          failed: metricsRes.tasks_failed || 0
        };
        return [...prev.slice(-19), newPoint];
      });

      setLoading(false);
    } catch (error) {
      console.error('Error fetching data:', error);
      setLoading(false);
    }
  };

  const createTask = async (taskData) => {
    try {
      const response = await fetch(`${API_URL}/tasks`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(taskData)
      });
      
      if (!response.ok) {
        throw new Error('Failed to create task');
      }
      
      fetchData();
      alert('Task created successfully!');
    } catch (error) {
      console.error('Error creating task:', error);
      alert('Error creating task: ' + error.message);
    }
  };

  const retryTask = async (taskId) => {
    try {
      const response = await fetch(`${API_URL}/tasks/${taskId}/retry`, { 
        method: 'POST' 
      });
      
      if (!response.ok) {
        throw new Error('Failed to retry task');
      }
      
      fetchData();
    } catch (error) {
      console.error('Error retrying task:', error);
      alert('Error retrying task: ' + error.message);
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-900 flex items-center justify-center">
        <div className="text-white text-xl">Loading TaskFlow Dashboard...</div>
      </div>
    );
  }

  const filteredTasks = filter === 'ALL' ? tasks : tasks.filter(t => t.status === filter);

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <header className="bg-gray-800 border-b border-gray-700 px-6 py-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <svg className="w-8 h-8 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 10V3L4 14h7v7l9-11h-7z" />
            </svg>
            <h1 className="text-2xl font-bold">TaskFlow Dashboard</h1>
          </div>
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-2 text-sm text-gray-400">
              <div className="w-2 h-2 bg-green-400 rounded-full animate-pulse"></div>
              Live Updates
            </div>
            <button onClick={fetchData} className="p-2 hover:bg-gray-700 rounded-lg transition">
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
            </button>
          </div>
        </div>
      </header>

      <div className="bg-gray-800 border-b border-gray-700 px-6">
        <div className="flex gap-6">
          {['overview', 'tasks', 'create'].map(tab => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`py-3 px-4 border-b-2 transition ${
                activeTab === tab
                  ? 'border-blue-400 text-white'
                  : 'border-transparent text-gray-400 hover:text-white'
              }`}
            >
              {tab.charAt(0).toUpperCase() + tab.slice(1)}
            </button>
          ))}
        </div>
      </div>

      <div className="p-6">
        {activeTab === 'overview' && metrics && (
          <div className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
              <MetricCard
                label="Tasks/Minute"
                value={(metrics.tasks_per_minute || 0).toFixed(1)}
                color="blue"
              />
              <MetricCard
                label="Success Rate"
                value={`${(metrics.success_rate || 0).toFixed(1)}%`}
                color="green"
              />
              <MetricCard
                label="P99 Latency"
                value={`${(metrics.p99_processing_time_ms || 0).toFixed(0)}ms`}
                color="yellow"
              />
              <MetricCard
                label="Active Workers"
                value={metrics.active_workers || 0}
                color="purple"
              />
            </div>

            <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
              <StatCard label="Processed" value={metrics.tasks_processed || 0} color="blue" />
              <StatCard label="Succeeded" value={metrics.tasks_succeeded || 0} color="green" />
              <StatCard label="Failed" value={metrics.tasks_failed || 0} color="red" />
              <StatCard label="Retrying" value={metrics.tasks_retried || 0} color="yellow" />
              <StatCard label="DLQ" value={metrics.tasks_dlq || 0} color="orange" />
              <StatCard label="Pending" value={stats?.PENDING || 0} color="gray" />
            </div>

            {metricsHistory.length > 0 && (
              <div className="bg-gray-800 rounded-lg p-6 border border-gray-700">
                <h2 className="text-xl font-semibold mb-4">Task Processing Trend</h2>
                <ResponsiveContainer width="100%" height={300}>
                  <LineChart data={metricsHistory}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                    <XAxis dataKey="time" stroke="#9CA3AF" />
                    <YAxis stroke="#9CA3AF" />
                    <Tooltip contentStyle={{ backgroundColor: '#1F2937', border: '1px solid #374151', color: '#fff' }} />
                    <Legend />
                    <Line type="monotone" dataKey="success" stroke="#10B981" name="Success" />
                    <Line type="monotone" dataKey="failed" stroke="#EF4444" name="Failed" />
                  </LineChart>
                </ResponsiveContainer>
              </div>
            )}
          </div>
        )}

        {activeTab === 'tasks' && (
          <div className="space-y-4">
            <div className="flex gap-2 flex-wrap">
              {['ALL', 'PENDING', 'SCHEDULED', 'PROCESSING', 'SUCCESS', 'FAILED', 'RETRYING', 'DEAD_LETTER'].map(status => (
                <button
                  key={status}
                  onClick={() => setFilter(status)}
                  className={`px-4 py-2 rounded-lg transition ${
                    filter === status
                      ? 'bg-blue-600 text-white'
                      : 'bg-gray-800 text-gray-300 hover:bg-gray-700'
                  }`}
                >
                  {status}
                </button>
              ))}
            </div>

            <div className="bg-gray-800 rounded-lg border border-gray-700 overflow-hidden">
              <div className="overflow-x-auto">
                <table className="w-full">
                  <thead className="bg-gray-700">
                    <tr>
                      <th className="px-4 py-3 text-left">ID</th>
                      <th className="px-4 py-3 text-left">Type</th>
                      <th className="px-4 py-3 text-left">Status</th>
                      <th className="px-4 py-3 text-left">Priority</th>
                      <th className="px-4 py-3 text-left">Retries</th>
                      <th className="px-4 py-3 text-left">Created</th>
                      <th className="px-4 py-3 text-left">Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredTasks.length === 0 ? (
                      <tr>
                        <td colSpan="7" className="px-4 py-8 text-center text-gray-400">
                          No tasks found
                        </td>
                      </tr>
                    ) : (
                      filteredTasks.map(task => (
                        <tr key={task.id} className="border-t border-gray-700 hover:bg-gray-750">
                          <td className="px-4 py-3">{task.id}</td>
                          <td className="px-4 py-3">
                            <span className="px-2 py-1 bg-gray-700 rounded text-sm">
                              {task.type}
                            </span>
                          </td>
                          <td className="px-4 py-3">
                            <StatusBadge status={task.status} />
                          </td>
                          <td className="px-4 py-3">
                            <PriorityBadge priority={task.priority} />
                          </td>
                          <td className="px-4 py-3">{task.retry_count}/{task.max_retries}</td>
                          <td className="px-4 py-3 text-sm text-gray-400">
                            {new Date(task.created_at).toLocaleString()}
                          </td>
                          <td className="px-4 py-3">
                            {(task.status === 'FAILED' || task.status === 'DEAD_LETTER') && (
                              <button
                                onClick={() => retryTask(task.id)}
                                className="px-3 py-1 bg-blue-600 hover:bg-blue-700 rounded text-sm transition"
                              >
                                Retry
                              </button>
                            )}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'create' && (
          <CreateTaskForm onSubmit={createTask} />
        )}
      </div>
    </div>
  );
}

function MetricCard({ label, value, color }) {
  return (
    <div className="bg-gray-800 rounded-lg p-6 border border-gray-700">
      <div className="flex items-center justify-between mb-2">
        <span className="text-gray-400">{label}</span>
      </div>
      <div className="text-3xl font-bold">{value}</div>
    </div>
  );
}

function StatCard({ label, value, color }) {
  const colors = {
    blue: 'text-blue-400',
    green: 'text-green-400',
    red: 'text-red-400',
    yellow: 'text-yellow-400',
    orange: 'text-orange-400',
    gray: 'text-gray-400'
  };

  return (
    <div className="bg-gray-800 rounded-lg p-4 border border-gray-700">
      <div className="text-sm text-gray-400 mb-1">{label}</div>
      <div className={`text-2xl font-bold ${colors[color] || 'text-white'}`}>{value}</div>
    </div>
  );
}

function StatusBadge({ status }) {
  const colors = {
    PENDING: 'bg-gray-600',
    SCHEDULED: 'bg-blue-600',
    PROCESSING: 'bg-yellow-600',
    SUCCESS: 'bg-green-600',
    FAILED: 'bg-red-600',
    RETRYING: 'bg-orange-600',
    DEAD_LETTER: 'bg-red-800'
  };

  return (
    <span className={`px-2 py-1 ${colors[status] || 'bg-gray-600'} rounded text-xs font-semibold`}>
      {status}
    </span>
  );
}

function PriorityBadge({ priority }) {
  const color = priority >= 8 ? 'bg-red-600' : priority >= 5 ? 'bg-yellow-600' : 'bg-gray-600';
  return (
    <span className={`px-2 py-1 ${color} rounded text-xs font-semibold`}>
      P{priority}
    </span>
  );
}

function CreateTaskForm({ onSubmit }) {
  const [taskType, setTaskType] = useState('send-email');
  const [priority, setPriority] = useState(5);
  const [payload, setPayload] = useState(JSON.stringify({
    to: 'test@example.com',
    subject: 'Test Email',
    body: 'Hello from TaskFlow!'
  }, null, 2));

  const handleCreate = () => {
    try {
      const parsedPayload = JSON.parse(payload);
      onSubmit({
        type: taskType,
        priority: parseInt(priority),
        payload: parsedPayload
      });
    } catch (error) {
      alert('Invalid JSON payload: ' + error.message);
    }
  };

  return (
    <div className="bg-gray-800 rounded-lg p-6 border border-gray-700 max-w-2xl">
      <h2 className="text-xl font-semibold mb-4">Create New Task</h2>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium mb-2">Task Type</label>
          <select
            value={taskType}
            onChange={(e) => setTaskType(e.target.value)}
            className="w-full bg-gray-700 border border-gray-600 rounded-lg px-4 py-2 text-white"
          >
            <option value="send-email">Send Email</option>
            <option value="process-image">Process Image</option>
            <option value="webhook-call">Webhook Call</option>
            <option value="generate-report">Generate Report</option>
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium mb-2">Priority (1-10)</label>
          <input
            type="number"
            min="1"
            max="10"
            value={priority}
            onChange={(e) => setPriority(e.target.value)}
            className="w-full bg-gray-700 border border-gray-600 rounded-lg px-4 py-2 text-white"
          />
        </div>

        <div>
          <label className="block text-sm font-medium mb-2">Payload (JSON)</label>
          <textarea
            value={payload}
            onChange={(e) => setPayload(e.target.value)}
            rows={8}
            className="w-full bg-gray-700 border border-gray-600 rounded-lg px-4 py-2 font-mono text-sm text-white"
          />
        </div>

        <button
          onClick={handleCreate}
          className="w-full bg-blue-600 hover:bg-blue-700 text-white font-semibold py-3 rounded-lg transition"
        >
          Create Task
        </button>
      </div>
    </div>
  );
}

export default App;
