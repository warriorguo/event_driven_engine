import { useEffect, useState } from 'react';
import { Button, Card, Badge } from '../common';
import { useProcessorStore } from '../../store/processorStore';
import { ProcessorEditor } from './ProcessorEditor';
import type { Processor } from '../../types';
import toast from 'react-hot-toast';

export function ProcessorList() {
  const { processors, fetchProcessors, toggleProcessor, deleteProcessor, loading } = useProcessorStore();
  const [showEditor, setShowEditor] = useState(false);
  const [editingProcessor, setEditingProcessor] = useState<Processor | null>(null);

  useEffect(() => {
    fetchProcessors();
  }, [fetchProcessors]);

  const handleToggle = async (name: string) => {
    try {
      await toggleProcessor(name);
      toast.success('Processor status updated');
    } catch {
      toast.error('Failed to update processor');
    }
  };

  const handleDelete = async (name: string) => {
    if (!confirm(`Are you sure you want to delete processor "${name}"?`)) return;
    try {
      await deleteProcessor(name);
      toast.success('Processor deleted');
    } catch {
      toast.error('Failed to delete processor');
    }
  };

  const handleEdit = (processor: Processor) => {
    setEditingProcessor(processor);
    setShowEditor(true);
  };

  const handleCreate = () => {
    setEditingProcessor(null);
    setShowEditor(true);
  };

  const handleEditorClose = () => {
    setShowEditor(false);
    setEditingProcessor(null);
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-gray-900">Processors</h3>
          <p className="text-sm text-gray-500">
            Manage event processors and their configurations.
          </p>
        </div>
        <Button onClick={handleCreate}>New Processor</Button>
      </div>

      {processors.length === 0 ? (
        <Card>
          <p className="text-center text-gray-500 py-8">
            No processors configured. Create one to get started.
          </p>
        </Card>
      ) : (
        <div className="space-y-3">
          {processors.map(processor => (
            <Card key={processor.name} className="flex items-center justify-between">
              <div className="flex-1">
                <div className="flex items-center gap-2">
                  <h4 className="font-medium text-gray-900">{processor.name}</h4>
                  <Badge variant={processor.enabled ? 'success' : 'default'}>
                    {processor.enabled ? 'Enabled' : 'Disabled'}
                  </Badge>
                </div>
                <p className="text-sm text-gray-500 mt-1">
                  {processor.tools.length} tool(s) configured
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => handleToggle(processor.name)}
                  loading={loading}
                >
                  {processor.enabled ? 'Disable' : 'Enable'}
                </Button>
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => handleEdit(processor)}
                >
                  Edit
                </Button>
                <Button
                  variant="danger"
                  size="sm"
                  onClick={() => handleDelete(processor.name)}
                >
                  Delete
                </Button>
              </div>
            </Card>
          ))}
        </div>
      )}

      {showEditor && (
        <ProcessorEditor
          processor={editingProcessor}
          onClose={handleEditorClose}
        />
      )}
    </div>
  );
}
