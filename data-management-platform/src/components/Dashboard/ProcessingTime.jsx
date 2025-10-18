import React from 'react';
import Card from '../UI/Card';
import '../../styles/components.css';

const ProcessingTime = ({ processingTime = '0s' }) => {
    return (
        <Card className="stats-card processing-time-card">
            <h3 className="stats-title">Processing Time</h3>
            <div className="processing-time-value">{processingTime}</div>
            <div className="processing-time-change">
                {processingTime !== '0s' ? '-0.3s faster' : ''}
            </div>
            <div className="processing-time-comparison">
                {processingTime !== '0s' ? `< 5.1s inner` : ''}
            </div>
        </Card>
    );
};

export default ProcessingTime;