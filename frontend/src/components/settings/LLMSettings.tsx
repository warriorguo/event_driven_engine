import { useState, useEffect } from 'react';
import { Button, Card, Badge } from '../common';
import { useSettingsStore } from '../../store/settingsStore';
import toast from 'react-hot-toast';

export function LLMSettings() {
  const { llmSettings, fetchLLMSettings, updateLLMSettings, testLLMConnection, loading } = useSettingsStore();
  const [provider, setProvider] = useState('openai');
  const [model, setModel] = useState('gpt-4o-mini');
  const [apiKey, setApiKey] = useState('');
  const [testResult, setTestResult] = useState<{ success: boolean; message: string } | null>(null);

  useEffect(() => {
    fetchLLMSettings();
  }, [fetchLLMSettings]);

  useEffect(() => {
    if (llmSettings) {
      setProvider(llmSettings.provider);
      setModel(llmSettings.model);
    }
  }, [llmSettings]);

  const handleSave = async () => {
    try {
      await updateLLMSettings({
        provider,
        model,
        api_key: apiKey || undefined,
      });
      setApiKey('');
      toast.success('LLM settings saved');
    } catch {
      toast.error('Failed to save LLM settings');
    }
  };

  const handleTest = async () => {
    try {
      const result = await testLLMConnection();
      setTestResult(result);
      if (result.success) {
        toast.success('Connection successful');
      } else {
        toast.error(result.message);
      }
    } catch {
      toast.error('Connection test failed');
    }
  };

  return (
    <Card>
      <div className="mb-4">
        <h3 className="text-lg font-medium text-gray-900">LLM Provider Settings</h3>
        <p className="text-sm text-gray-500">
          Configure the LLM provider for event classification and processing.
        </p>
      </div>

      <div className="space-y-4">
        <div>
          <label htmlFor="provider" className="block text-sm font-medium text-gray-700">
            Provider
          </label>
          <select
            id="provider"
            value={provider}
            onChange={(e) => setProvider(e.target.value)}
            className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm border p-2"
          >
            <option value="openai">OpenAI</option>
          </select>
        </div>

        <div>
          <label htmlFor="model" className="block text-sm font-medium text-gray-700">
            Model
          </label>
          <select
            id="model"
            value={model}
            onChange={(e) => setModel(e.target.value)}
            className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm border p-2"
          >
            <option value="gpt-4o-mini">GPT-4o Mini</option>
            <option value="gpt-4o">GPT-4o</option>
            <option value="gpt-4-turbo">GPT-4 Turbo</option>
            <option value="gpt-3.5-turbo">GPT-3.5 Turbo</option>
          </select>
        </div>

        <div>
          <label htmlFor="apiKey" className="block text-sm font-medium text-gray-700">
            API Key
          </label>
          <div className="mt-1 flex gap-2">
            <input
              type="password"
              id="apiKey"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              placeholder={llmSettings?.has_api_key ? '********' : 'Enter API key'}
              className="block flex-1 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm border p-2"
            />
            {llmSettings?.has_api_key && (
              <Badge variant="success">Configured</Badge>
            )}
          </div>
          <p className="mt-1 text-xs text-gray-500">
            Leave blank to keep existing key
          </p>
        </div>

        {testResult && (
          <div className={`p-3 rounded-md ${testResult.success ? 'bg-green-50' : 'bg-red-50'}`}>
            <p className={`text-sm ${testResult.success ? 'text-green-700' : 'text-red-700'}`}>
              {testResult.message}
            </p>
          </div>
        )}

        <div className="flex gap-2 pt-4">
          <Button onClick={handleSave} loading={loading}>
            Save Settings
          </Button>
          <Button variant="secondary" onClick={handleTest} loading={loading}>
            Test Connection
          </Button>
        </div>
      </div>
    </Card>
  );
}
