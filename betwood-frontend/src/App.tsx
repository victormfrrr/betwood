import { useState, useEffect } from 'react';
import { api } from './api';
import { ArbitrageOpportunity } from './types';
import './App.css';

function App() {
  const [arbitrages, setArbitrages] = useState<ArbitrageOpportunity[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    loadArbitrages();
  }, []);

  const loadArbitrages = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await api.getArbitrages();
      setArbitrages(data);
    } catch (err) {
      setError('Falha ao carregar oportunidades. Usando dados de exemplo.');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="app">
      <header className="header">
        <h1>🏹 Betwood</h1>
        <p className="subtitle">Arbitragem Esportiva Inteligente</p>
      </header>

      <main className="main-content">
        {loading && <div className="loading">Carregando oportunidades...</div>}
        
        {error && (
          <div className="alert alert-warning">
            ⚠️ {error}
          </div>
        )}

        {!loading && arbitrages.length === 0 && (
          <div className="empty-state">
            <p>Nenhuma oportunidade de arbitragem encontrada no momento.</p>
            <button onClick={loadArbitrages} className="btn btn-primary">
              Atualizar
            </button>
          </div>
        )}

        <div className="arbitrage-list">
          {arbitrages.map((arb) => (
            <div key={arb.id} className="arbitrage-card">
              <div className="card-header">
                <span className="sport-badge">{arb.sport}</span>
                <span className="roi-badge">+{arb.roi}% ROI</span>
              </div>
              
              <h3 className="event-title">{arb.event}</h3>
              <p className="event-time">
                {new Date(arb.startTime).toLocaleString('pt-BR')}
              </p>

              <div className="outcomes-grid">
                {arb.outcomes.map((outcome, idx) => (
                  <div key={idx} className="outcome-item">
                    <div className="outcome-name">{outcome.name}</div>
                    <div className="outcome-odd">{outcome.odd.toFixed(2)}</div>
                    <div className="outcome-bookmaker">{outcome.bookmaker.name}</div>
                  </div>
                ))}
              </div>

              <div className="stakes-section">
                <h4>Distribuição de Apostas (R$ {arb.totalStake})</h4>
                <div className="stakes-table">
                  <div className="stakes-row header">
                    <span>Resultado</span>
                    <span>Casa</span>
                    <span>Odd</span>
                    <span>Valor</span>
                    <span>Retorno</span>
                  </div>
                  {arb.stakes.map((stake, idx) => (
                    <div key={idx} className="stakes-row">
                      <span>{stake.outcome}</span>
                      <span>{stake.bookmaker}</span>
                      <span>{stake.odd.toFixed(2)}</span>
                      <span>R$ {stake.stake.toFixed(2)}</span>
                      <span>R$ {stake.potentialReturn.toFixed(2)}</span>
                    </div>
                  ))}
                </div>
              </div>

              <div className="card-footer">
                <div className="profit-info">
                  <strong>Lucro Garantido:</strong> R$ {arb.profit.toFixed(2)}
                </div>
                <button className="btn btn-success">
                  Calcular Personalizado
                </button>
              </div>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}

export default App;
