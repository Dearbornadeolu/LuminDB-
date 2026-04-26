import { useEffect, useState } from 'react'
import { Layout } from './components/layout/Layout'
import { LuminGrid } from './components/grid/LuminGrid'
import { CreateRowModal } from './components/modals/CreateRowModal'
import { SQLConsole } from './components/console/SQLConsole'
import { useAppStore } from './stores/appStore'
import { fetchAPI, api } from './api/client'
import type { TableMetadata } from './types'
import { Download, Terminal } from 'lucide-react'

function App() {
  const { 
    currentSchema, currentTable, tableMetadata, rows,
    setTableMetadata, setRows,
    error, setError, setLoading 
  } = useAppStore();

  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showConsole, setShowConsole] = useState(false);

  useEffect(() => {
    if (currentSchema && currentTable) {
      loadTableData(currentSchema, currentTable);
    }
  }, [currentSchema, currentTable]);

  const loadTableData = async (schema: string, table: string) => {
    setLoading(true);
    setError(null);
    try {
      const meta = await fetchAPI<TableMetadata>(`/schemas/${schema}/tables/${table}`);
      setTableMetadata(meta);
      
      const rowData = await fetchAPI<any[]>(`/schemas/${schema}/tables/${table}/rows`);
      setRows(rowData);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const handleUpdateRow = async (pk: any, updates: any) => {
    if (!currentSchema || !currentTable) return;
    try {
      await api.patch(`/schemas/${currentSchema}/tables/${currentTable}/rows`, { pk, updates });
      // Refresh data after update to ensure we have latest state
      loadTableData(currentSchema, currentTable);
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleAddRow = async (data: any) => {
    if (!currentSchema || !currentTable) return;
    try {
      await api.post(`/schemas/${currentSchema}/tables/${currentTable}/rows`, data);
      loadTableData(currentSchema, currentTable);
    } catch (err: any) {
      setError(err.message);
      throw err;
    }
  };

  const handleDeleteRow = async (pk: any) => {
    if (!currentSchema || !currentTable) return;
    try {
      await api.delete(`/schemas/${currentSchema}/tables/${currentTable}/rows`, { pk });
      loadTableData(currentSchema, currentTable);
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleExport = () => {
    if (!currentSchema || !currentTable) return;
    window.open(`/api/v1/schemas/${currentSchema}/tables/${currentTable}/export`, '_blank');
  };

  return (
    <Layout>
      {error && (
        <div className="absolute top-4 right-4 bg-red-500/10 border border-red-500/50 text-red-500 px-4 py-3 rounded-lg shadow-xl z-50 animate-in fade-in slide-in-from-top-4 backdrop-blur-md flex items-center justify-between min-w-[200px]">
          <p className="text-sm font-medium">Error: {error}</p>
          <button onClick={() => setError(null)} className="ml-4 opacity-70 hover:opacity-100 text-lg">×</button>
        </div>
      )}

      {currentTable ? (
        <div className="flex-1 flex flex-col p-8 overflow-hidden">
          <header className="mb-6 flex-shrink-0 flex justify-between items-end">
            <div>
              <div className="flex items-center gap-3 mb-1">
                <h2 className="text-2xl font-bold tracking-tight text-text-primary">{currentTable}</h2>
                <div className="px-2 py-0.5 bg-bg-elevated rounded text-[10px] font-mono border border-border-default text-text-muted uppercase">
                  {currentSchema}
                </div>
              </div>
              <p className="text-text-secondary text-sm">
                {tableMetadata ? `Browsing all columns and rows.` : 'Loading metadata...'}
              </p>
            </div>
            
            <div className="flex items-center gap-3">
              <button 
                onClick={() => setShowConsole(true)}
                className="bg-gradient-to-b from-white to-slate-50 hover:to-slate-100 text-slate-700 px-4 py-2 rounded-lg font-medium text-sm border border-slate-200 shadow-sm transition-all flex items-center gap-2 active:scale-95"
              >
                <Terminal size={16} className="text-slate-400 group-hover:text-slate-600" /> Workshop
              </button>
              
              <button 
                onClick={handleExport}
                className="bg-gradient-to-b from-white to-slate-50 hover:to-slate-100 text-slate-700 px-4 py-2 rounded-lg font-medium text-sm border border-slate-200 shadow-sm transition-all flex items-center gap-2 active:scale-95 group"
              >
                <Download size={16} className="text-slate-400 group-hover:text-slate-600" /> Export CSV
              </button>

              <button 
                onClick={() => setShowCreateModal(true)}
                className="bg-sky-500 hover:bg-sky-600 text-white px-5 py-2 rounded-lg font-medium text-sm transition-all flex items-center gap-2 shadow-md shadow-sky-500/25 active:scale-95 ml-2"
              >
                <span className="text-lg font-light">+</span> Add Row
              </button>
            </div>
          </header>
          
          <div className="flex-1 min-h-0">
            {tableMetadata && (rows?.length ?? 0) >= 0 ? (
              <LuminGrid 
                columns={tableMetadata.columns} 
                data={rows} 
                onUpdateRow={handleUpdateRow}
                onDeleteRow={handleDeleteRow}
              />
            ) : (
              <div className="bg-bg-secondary border border-border-default rounded-xl h-full flex items-center justify-center">
                <div className="text-center animate-pulse">
                  <div className="w-12 h-12 bg-lumin-primary/20 rounded-full flex items-center justify-center mx-auto mb-4">
                    <div className="w-6 h-6 border-2 border-lumin-primary border-t-transparent rounded-full animate-spin" />
                  </div>
                  <p className="text-text-muted italic">Fetching records...</p>
                </div>
              </div>
            )}
          </div>
        </div>
      ) : (
        <div className="flex-1 flex items-center justify-center text-center p-8 bg-gradient-to-br from-bg-primary via-bg-primary to-bg-elevated">
          <div className="max-w-md">
            <div className="w-20 h-20 bg-white rounded-3xl flex items-center justify-center mx-auto mb-8 shadow-xl border border-border-default rotate-3 hover:rotate-0 transition-transform duration-500 group">
              <span className="text-4xl group-hover:scale-110 transition-transform">🔦</span>
            </div>
            <h2 className="text-2xl font-bold text-text-primary mb-3">Welcome to LuminDB</h2>
            <p className="text-text-secondary leading-relaxed">
              Visibility without complexity. Select a table from the sidebar to explore your database structure and contents in real-time.
            </p>
            <div className="mt-8 flex items-center justify-center gap-4 text-[10px] uppercase tracking-widest font-semibold text-text-muted">
              <span className="px-3 py-1 bg-white rounded-full border border-border-default shadow-sm text-text-secondary">Light Theme Active</span>
              <span className="w-1 h-1 bg-text-muted rounded-full opacity-30"></span>
              <span className="px-3 py-1 bg-white rounded-full border border-border-default shadow-sm">PostgreSQL Ready</span>
            </div>
          </div>
        </div>
      )}

      {showCreateModal && tableMetadata && (
        <CreateRowModal 
          columns={tableMetadata.columns}
          onClose={() => setShowCreateModal(false)}
          onSave={handleAddRow}
        />
      )}

      {showConsole && (
        <SQLConsole onClose={() => setShowConsole(false)} />
      )}
    </Layout>
  )
}

export default App
