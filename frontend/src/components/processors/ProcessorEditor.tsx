import { useState, useEffect } from 'react';
import { Modal, Button } from '../common';
import { useProcessorStore } from '../../store/processorStore';
import type { Processor, Tool } from '../../types';
import toast from 'react-hot-toast';

interface ProcessorEditorProps {
  processor: Processor | null;
  onClose: () => void;
}

export function ProcessorEditor({ processor, onClose }: ProcessorEditorProps) {
  const { createProcessor, updateProcessor, loading } = useProcessorStore();
  const [name, setName] = useState('');
  const [specMd, setSpecMd] = useState('');
  const [tools, setTools] = useState<Tool[]>([]);

  const isEditing = !!processor;

  useEffect(() => {
    if (processor) {
      setName(processor.name);
      setSpecMd(processor.spec_md);
      setTools(processor.tools);
    } else {
      setName('');
      setSpecMd('');
      setTools([]);
    }
  }, [processor]);

  const handleAddTool = () => {
    setTools([
      ...tools,
      {
        type: 'shell',
        name: '',
        description: '',
        command: '',
        timeout_seconds: 30,
      },
    ]);
  };

  const handleUpdateTool = (index: number, field: keyof Tool, value: string | number) => {
    const newTools = [...tools];
    newTools[index] = { ...newTools[index], [field]: value };
    setTools(newTools);
  };

  const handleRemoveTool = (index: number) => {
    setTools(tools.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    try {
      if (isEditing) {
        await updateProcessor(processor.name, {
          spec_md: specMd,
          tools,
        });
        toast.success('Processor updated');
      } else {
        await createProcessor({
          name,
          spec_md: specMd,
          tools,
        });
        toast.success('Processor created');
      }
      onClose();
    } catch {
      toast.error(`Failed to ${isEditing ? 'update' : 'create'} processor`);
    }
  };

  return (
    <Modal
      isOpen={true}
      onClose={onClose}
      title={isEditing ? `Edit Processor: ${processor.name}` : 'Create Processor'}
      size="xl"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        {!isEditing && (
          <div>
            <label htmlFor="name" className="block text-sm font-medium text-gray-700">
              Name
            </label>
            <input
              type="text"
              id="name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm border p-2"
              required
              pattern="[a-z0-9_-]+"
              title="Lowercase letters, numbers, underscores, and hyphens only"
            />
          </div>
        )}

        <div>
          <label htmlFor="spec" className="block text-sm font-medium text-gray-700">
            Specification (Markdown)
          </label>
          <textarea
            id="spec"
            value={specMd}
            onChange={(e) => setSpecMd(e.target.value)}
            rows={10}
            className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm border p-2 font-mono"
            required
          />
        </div>

        <div>
          <div className="flex items-center justify-between mb-2">
            <label className="block text-sm font-medium text-gray-700">Tools</label>
            <Button type="button" variant="secondary" size="sm" onClick={handleAddTool}>
              Add Tool
            </Button>
          </div>

          <div className="space-y-3">
            {tools.map((tool, index) => (
              <div key={index} className="border rounded-md p-3 bg-gray-50">
                <div className="flex justify-between mb-2">
                  <span className="text-sm font-medium">Tool {index + 1}</span>
                  <button
                    type="button"
                    onClick={() => handleRemoveTool(index)}
                    className="text-red-500 hover:text-red-700 text-sm"
                  >
                    Remove
                  </button>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="block text-xs text-gray-500">Name</label>
                    <input
                      type="text"
                      value={tool.name}
                      onChange={(e) => handleUpdateTool(index, 'name', e.target.value)}
                      className="mt-1 block w-full rounded border p-1.5 text-sm"
                      required
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-500">Timeout (seconds)</label>
                    <input
                      type="number"
                      value={tool.timeout_seconds || 30}
                      onChange={(e) => handleUpdateTool(index, 'timeout_seconds', parseInt(e.target.value))}
                      className="mt-1 block w-full rounded border p-1.5 text-sm"
                      min={1}
                      max={300}
                    />
                  </div>
                  <div className="col-span-2">
                    <label className="block text-xs text-gray-500">Description</label>
                    <input
                      type="text"
                      value={tool.description}
                      onChange={(e) => handleUpdateTool(index, 'description', e.target.value)}
                      className="mt-1 block w-full rounded border p-1.5 text-sm"
                      required
                    />
                  </div>
                  <div className="col-span-2">
                    <label className="block text-xs text-gray-500">Command</label>
                    <input
                      type="text"
                      value={tool.command || ''}
                      onChange={(e) => handleUpdateTool(index, 'command', e.target.value)}
                      className="mt-1 block w-full rounded border p-1.5 text-sm font-mono"
                      placeholder="echo 'Hello World'"
                    />
                  </div>
                </div>
              </div>
            ))}

            {tools.length === 0 && (
              <p className="text-sm text-gray-500 text-center py-4">
                No tools configured. Add a tool to enable command execution.
              </p>
            )}
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-4 border-t">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" loading={loading}>
            {isEditing ? 'Update' : 'Create'} Processor
          </Button>
        </div>
      </form>
    </Modal>
  );
}
