import { useState } from 'react';
import { ClassifierConfig, LLMSettings } from '../components/settings';
import { ProcessorList } from '../components/processors';

type Tab = 'classifier' | 'processors' | 'llm';

export function SettingsPage() {
  const [activeTab, setActiveTab] = useState<Tab>('classifier');

  const tabs: { id: Tab; label: string }[] = [
    { id: 'classifier', label: 'Classifier' },
    { id: 'processors', label: 'Processors' },
    { id: 'llm', label: 'LLM Provider' },
  ];

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b px-6 py-4">
        <h1 className="text-xl font-semibold text-gray-900">Settings</h1>
      </header>

      <div className="max-w-4xl mx-auto p-6">
        {/* Tabs */}
        <div className="border-b border-gray-200 mb-6">
          <nav className="-mb-px flex space-x-8">
            {tabs.map(tab => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`py-4 px-1 border-b-2 font-medium text-sm ${
                  activeTab === tab.id
                    ? 'border-blue-500 text-blue-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </nav>
        </div>

        {/* Content */}
        <div>
          {activeTab === 'classifier' && <ClassifierConfig />}
          {activeTab === 'processors' && <ProcessorList />}
          {activeTab === 'llm' && <LLMSettings />}
        </div>
      </div>
    </div>
  );
}
