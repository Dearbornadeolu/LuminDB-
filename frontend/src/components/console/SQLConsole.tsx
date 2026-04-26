import React, { useState } from 'react';
import { Play, X, Terminal, Table as TableIcon } from 'lucide-react';
import { api } from '../../api/client';
import { LuminGrid } from '../grid/LuminGrid';

interface SQLConsoleProps {
  onClose: () => void;
}

export const SQLConsole: React.FC<SQLConsoleProps> = ({ onClose }) => {
  const [query, setQuery] = useState('SELECT * FROM information_schema.tables LIMIT 10;');
  const [results, setResults] = useState<{ columns: any[]; data: any[] } | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleRun = async () => {
    setIsLoading(true);
    setError(null);
    try {
      const data = await api.post<{ columns: any[]; data: any[] }>('/query', { sql: query });
      setResults(data);
    } catch (err: any) {
      setError(err.message);
      setResults(null);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-[100] flex flex-col bg-bg-primary animate-in slide-in-from-bottom-10 duration-300">
      <header className="p-4 border-b border-border-default flex items-center justify-between bg-bg-secondary">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 bg-lumin-primary/20 rounded-lg flex items-center justify-center text-lumin-primary">
            <Terminal size={18} />
          </div>
          <h2 className="text-xl font-bold text-white tracking-tight">SQL Workbench</h2>
        </div>
        <button 
          onClick={onClose}
          className="p-2 hover:bg-bg-elevated rounded-xl transition-colors text-text-muted hover:text-white"
        >
          <X size={24} />
        </button>
      </header>

      <div className="flex-1 flex flex-col min-h-0 bg-bg-secondary/30">
        <div className="p-4 flex-shrink-0 border-b border-border-default bg-bg-secondary/50">
          <div className="relative group">
            <textarea
              autoFocus
              className="w-full h-48 bg-bg-primary border border-border-default rounded-2xl p-6 font-mono text-sm text-white outline-none focus:border-lumin-primary transition-all shadow-inner resize-none custom-scrollbar"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Enter your SQL query here..."
            />
            <div className="absolute bottom-4 right-4 flex items-center gap-3">
               <span className="text-[10px] text-text-muted font-mono uppercase tracking-widest bg-bg-secondary px-2 py-1 rounded-md border border-border-default">
                  Press CMD+Enter to run
               </span>
               <button
                onClick={handleRun}
                disabled={isLoading}
                className="bg-lumin-primary hover:bg-lumin-primary-hover disabled:opacity-50 text-white px-6 py-2.5 rounded-xl font-bold transition-all shadow-xl shadow-lumin-primary/20 flex items-center gap-2 group/btn active:scale-95"
              >
                {isLoading ? (
                  <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                ) : (
                  <Play size={16} className="fill-current" />
                )}
                Run Query
              </button>
            </div>
          </div>
        </div>

        <div className="flex-1 min-h-0 flex flex-col p-6 overflow-hidden">
          {error && (
            <div className="bg-red-500/10 border border-red-500/20 text-red-400 p-4 rounded-xl font-mono text-sm flex items-start gap-3 animate-in fade-in slide-in-from-top-2">
              <span className="font-bold flex-shrink-0 underline">QUERY_ERROR:</span>
              <p>{error}</p>
            </div>
          )}

          {results ? (
            <div className="flex-1 flex flex-col min-h-0 animate-in fade-in duration-500">
               <div className="flex items-center justify-between mb-4">
                  <div className="flex items-center gap-2 text-xs font-semibold text-text-muted uppercase tracking-wider">
                     <TableIcon size={14} />
                     <span>Result Set • {results.data.length} rows</span>
                  </div>
               </div>
               <div className="flex-1 min-h-0">
                  <LuminGrid columns={results.columns} data={results.data} />
               </div>
            </div>
          ) : !error && (
            <div className="flex-1 flex flex-col items-center justify-center text-center opacity-40">
              <div className="w-20 h-20 bg-bg-secondary rounded-full flex items-center justify-center mb-6 border border-border-default">
                <Terminal size={32} />
              </div>
              <p className="text-text-secondary text-sm font-medium">Results will appear here after execution</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
