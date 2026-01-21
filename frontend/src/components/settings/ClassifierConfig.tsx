import { useState, useEffect } from 'react';
import { Button, Card } from '../common';
import { useSettingsStore } from '../../store/settingsStore';
import toast from 'react-hot-toast';

export function ClassifierConfig() {
  const { classifierSpec, fetchClassifierSpec, updateClassifierSpec, loading } = useSettingsStore();
  const [spec, setSpec] = useState('');
  const [isDirty, setIsDirty] = useState(false);

  useEffect(() => {
    fetchClassifierSpec();
  }, [fetchClassifierSpec]);

  useEffect(() => {
    setSpec(classifierSpec);
    setIsDirty(false);
  }, [classifierSpec]);

  const handleChange = (value: string) => {
    setSpec(value);
    setIsDirty(value !== classifierSpec);
  };

  const handleSave = async () => {
    try {
      await updateClassifierSpec(spec);
      setIsDirty(false);
      toast.success('Classifier spec saved');
    } catch {
      toast.error('Failed to save classifier spec');
    }
  };

  const handleReset = () => {
    setSpec(classifierSpec);
    setIsDirty(false);
  };

  return (
    <Card>
      <div className="flex items-center justify-between mb-4">
        <div>
          <h3 className="text-lg font-medium text-gray-900">Classifier Specification</h3>
          <p className="text-sm text-gray-500">
            Define how events should be classified and assigned to processors.
          </p>
        </div>
        <div className="flex gap-2">
          {isDirty && (
            <Button variant="ghost" size="sm" onClick={handleReset}>
              Reset
            </Button>
          )}
          <Button size="sm" onClick={handleSave} loading={loading} disabled={!isDirty}>
            Save
          </Button>
        </div>
      </div>

      <textarea
        value={spec}
        onChange={(e) => handleChange(e.target.value)}
        className="w-full h-96 font-mono text-sm border rounded-md p-3 focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
        placeholder="Enter classifier specification in Markdown..."
      />

      <p className="mt-2 text-xs text-gray-500">
        Use {'{{processors}}'} placeholder to inject the list of available processors.
      </p>
    </Card>
  );
}
