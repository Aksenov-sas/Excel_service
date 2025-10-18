import React from 'react';
import Card from '../UI/Card';
import '../../styles/components.css';

const StatsCard = ({ title, value, change, trend }) => {
    const isPositive = trend === 'up';
    const isFlat = trend === 'flat';

    return (
        <Card className="stats-card">
            <div className="stats-header">
                <h3 className="stats-title">{title}</h3>
                {!isFlat && (
                    <div className={`trend-indicator ${trend}`}>
                        {trend === 'up' ? '↗' : '↘'}
                    </div>
                )}
            </div>
            <div className="stats-value">{value}</div>
            {change && (
                <div className={`stats-change ${isPositive ? 'positive' : 'negative'}`}>
                    {change}
                </div>
            )}
        </Card>
    );
};

export default StatsCard;