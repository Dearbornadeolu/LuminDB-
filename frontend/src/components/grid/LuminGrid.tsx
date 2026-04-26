import React, { useMemo } from 'react';
import {
  useReactTable,
  getCoreRowModel,
  flexRender,
  createColumnHelper,
} from '@tanstack/react-table';
import { Trash2 } from 'lucide-react';
import type { Column as DBColumn } from '../../types';
import { EditableCell } from './EditableCell';

interface LuminGridProps {
  columns: DBColumn[];
  data: any[];
  onUpdateRow?: (pk: any, updates: any) => Promise<void>;
  onDeleteRow?: (pk: any) => Promise<void>;
}

export const LuminGrid: React.FC<LuminGridProps> = ({ columns, data, onUpdateRow, onDeleteRow }) => {
  const columnHelper = createColumnHelper<any>();

  const tableColumns = useMemo(() => {
    if (!columns || !Array.isArray(columns)) return [];
    
    const cols: any[] = [
      columnHelper.display({
        id: 'rowIndex',
        header: () => null,
        cell: (info) => (
          <div className="text-center font-semibold text-slate-400 select-none">
            {info.row.index + 1}
          </div>
        ),
      }),
      ...columns.map((col) =>
      columnHelper.accessor(col.name, {
        header: () => (
          <div className="flex flex-col items-start gap-1">
            <span className="font-semibold text-slate-700">{col.name}</span>
            <span className="text-[10px] font-mono px-1 py-0.5 bg-white/60 rounded text-slate-500 border border-slate-200 uppercase tracking-wider">
              {col.dataType}
            </span>
          </div>
        ),
        cell: (info) => (
          <EditableCell 
            value={info.getValue()} 
            dataType={col.dataType}
            onSave={(newValue) => {
              if (!onUpdateRow) return;
              
              // Extract PKs from the row
              const pkCols = columns.filter(c => c.isPrimaryKey);
              const pkValues: any = {};
              pkCols.forEach(c => {
                pkValues[c.name] = info.row.original[c.name];
              });
              
              const updates = { [col.name]: newValue };
              onUpdateRow(pkValues, updates);
            }}
          />
        ),
      })
    )];

    // Add Action Column
    if (onDeleteRow) {
      cols.push(
        columnHelper.display({
          id: 'actions',
          header: () => <div className="text-center font-semibold text-slate-700">Actions</div>,
          cell: (info) => (
            <div className="flex justify-center">
              <button 
                onClick={() => {
                  if (confirm('Are you sure you want to delete this row?')) {
                    const pkCols = columns.filter(c => c.isPrimaryKey);
                    const pkValues: any = {};
                    pkCols.forEach(c => {
                      pkValues[c.name] = info.row.original[c.name];
                    });
                    onDeleteRow(pkValues);
                  }
                }}
                className="text-text-muted hover:text-red-500 p-1 hover:bg-red-500/10 rounded transition-all"
                title="Delete Row"
              >
                <Trash2 size={16} />
              </button>
            </div>
          ),
        })
      );
    }

    return cols;
  }, [columns, onUpdateRow, onDeleteRow]);

  const table = useReactTable({
    data: data || [],
    columns: tableColumns,
    getCoreRowModel: getCoreRowModel(),
  });

  return (
    <div className="w-full h-full flex flex-col border border-border-default rounded-lg bg-white shadow-sm overflow-hidden">
      <div className="flex-1 overflow-auto custom-scrollbar">
        <table className="w-full border-collapse text-sm text-left whitespace-nowrap">
          <thead className="sticky top-0 z-10 bg-blue-50/90 backdrop-blur-sm border-b border-border-default shadow-sm">
            {table.getHeaderGroups().map((headerGroup) => (
              <tr key={headerGroup.id}>
                {headerGroup.headers.map((header) => (
                  <th
                    key={header.id}
                    className="p-3 border-r border-border-default last:border-0 min-w-[150px]"
                  >
                    {flexRender(header.column.columnDef.header, header.getContext())}
                  </th>
                ))}
              </tr>
            ))}
          </thead>
          <tbody>
            {table.getRowModel().rows.map((row) => (
              <tr 
                key={row.id} 
                className="group hover:bg-blue-50/50 transition-colors even:bg-slate-50/50"
              >
                {row.getVisibleCells().map((cell) => (
                  <td
                    key={cell.id}
                    className={`p-0 border-r border-b border-border-default last:border-r-0 font-mono text-[13px] text-text-primary ${
                      cell.column.id === 'rowIndex' ? 'bg-slate-50 w-12 sticky left-0 z-20 border-r-2 border-r-border-default' : 'relative'
                    }`}
                  >
                    <div className={cell.column.id === 'rowIndex' ? 'p-3' : 'p-2 w-full h-full'}>
                      {flexRender(cell.column.columnDef.cell, cell.getContext())}
                    </div>
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      
      <div className="p-3 border-t border-border-default bg-bg-elevated/20 flex items-center justify-between text-xs text-text-secondary">
        <div>
          Showing {data.length} rows
        </div>
        <div className="flex items-center gap-2">
           <span className="font-mono bg-bg-primary px-2 py-1 rounded border border-border-default">Page 1</span>
        </div>
      </div>
    </div>
  );
};
