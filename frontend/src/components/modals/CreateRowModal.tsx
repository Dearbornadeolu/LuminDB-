import React, { useState } from 'react';
import { X } from 'lucide-react';
import type { Column } from '../../types';

interface CreateRowModalProps {
  columns: Column[];
  onClose: () => void;
  onSave: (data: any) => Promise<void>;
}

export const CreateRowModal: React.FC<CreateRowModalProps> = ({ columns, onClose, onSave }) => {
  const [formData, setFormData] = useState<any>({});
  const [isSaving, setIsSaving] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSaving(true);
    try {
      await onSave(formData);
      onClose();
    } catch (err: any) {
      console.error(err);
    } finally {
      setIsSaving(false);
    }
  };

  const handleInputChange = (colName: string, value: string) => {
    setFormData((prev: any) => ({ ...prev, [colName]: value }));
  };

  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-bg-primary/80 backdrop-blur-sm animate-in fade-in duration-200">
      <div className="bg-bg-secondary border border-border-default rounded-2xl shadow-2xl w-full max-w-lg overflow-hidden flex flex-col max-h-[90vh]">
        <div className="p-6 border-b border-border-default flex items-center justify-between bg-bg-elevated/20">
          <h3 className="text-xl font-bold text-white">Add New Row</h3>
          <button onClick={onClose} className="p-2 hover:bg-bg-elevated rounded-lg transition-colors text-text-muted hover:text-white">
            <X size={20} />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="flex-1 overflow-y-auto p-6 space-y-4 custom-scrollbar">
          {columns.map((col) => (
            <div key={col.name} className="space-y-1.5">
              <label className="text-sm font-semibold text-text-secondary flex items-center gap-2">
                {col.name}
                <span className="text-[10px] font-mono px-1.5 py-0.5 bg-bg-primary rounded text-text-muted border border-border-default uppercase">
                  {col.dataType}
                </span>
                {col.isPrimaryKey && <span className="text-[10px] text-lumin-accent font-bold">PK</span>}
              </label>
              <input
                className="w-full bg-bg-elevated border border-border-default rounded-lg px-3 py-2 outline-none text-white focus:border-lumin-primary transition-colors"
                placeholder={col.defaultValue || (col.isNullable ? 'NULL' : 'Required...')}
                value={formData[col.name] || ''}
                onChange={(e) => handleInputChange(col.name, e.target.value)}
                required={!col.isNullable && !col.defaultValue}
              />
            </div>
          ))}
        </form>

        <div className="p-6 border-t border-border-default bg-bg-elevated/20 flex justify-end gap-3">
          <button
            type="button"
            onClick={onClose}
            className="px-4 py-2 text-text-secondary font-semibold hover:text-white transition-colors"
          >
            Cancel
          </button>
          <button
            onClick={handleSubmit}
            disabled={isSaving}
            className="bg-lumin-primary hover:bg-lumin-primary-hover disabled:opacity-50 text-white px-6 py-2 rounded-xl font-bold transition-all shadow-lg shadow-lumin-primary/20 flex items-center gap-2"
          >
            {isSaving ? 'Saving...' : 'Add Row'}
          </button>
        </div>
      </div>
    </div>
  );
};
