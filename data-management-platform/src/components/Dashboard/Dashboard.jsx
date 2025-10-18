import React, { useState, useEffect } from 'react';
import StatsCard from './StatsCard';
import ActivityOverview from './ActivityOverview';
import RecentActivity from './RecentActivity';
import ProcessingTime from './ProcessingTime';
import MetricsChart from './MetricsChart';
import QuickActions from './QuickActions';
import TeamMembers from './TeamMembers';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const Dashboard = () => {
    const [stats, setStats] = useState({
        totalProjects: 0,
        teamMembers: 0,
        dataProcessed: 0,
        processingTime: '0s',
        change: '+0%'
    });

    useEffect(() => {
        loadDashboardStats();
    }, []);

    const loadDashboardStats = async () => {
        try {
            // Try to get the real dashboard statistics from the API
            const response = await ApiClient.getDashboardStats();
            
            setStats({
                totalProjects: response.total_projects,
                teamMembers: response.team_members,
                dataProcessed: response.data_processed,
                processingTime: response.processing_time,
                change: response.change ? `+${Math.floor(response.total_projects / 2)} this month` : '+0 this month'
            });
        } catch (error) {
            console.error('Failed to load dashboard stats:', error);
            // Fallback to using the getTables data if the dedicated endpoint fails
            try {
                const tables = await ApiClient.getTables();
                const totalProjects = tables.length;
                const dataProcessed = tables.reduce((sum, table) => sum + (table.row_count || 0), 0);
                
                setStats({
                    totalProjects,
                    teamMembers: 0,
                    dataProcessed: dataProcessed,
                    processingTime: '2.4s',
                    change: totalProjects > 0 ? `+${Math.floor(totalProjects / 2)} this month` : '+0 this month'
                });
            } catch (fallbackError) {
                console.error('Fallback also failed:', fallbackError);
                // Show 0 values if both attempts fail
                setStats({
                    totalProjects: 0,
                    teamMembers: 0,
                    dataProcessed: 0,
                    processingTime: '0s',
                    change: '+0%'
                });
            }
        }
    };

    return (
        <div className="dashboard">
            <header className="dashboard-header">
                <div className="header-content">
                    <h1>Dashboard</h1>
                    <p>Welcome back! Here's an overview of your data management platform.</p>
                </div>
                <div className="header-actions">
                    <button className="btn-primary" onClick={loadDashboardStats}>Refresh Data</button>
                    <button className="btn-secondary">Settings</button>
                </div>
            </header>

            {/* Основные метрики */}
            <section className="main-metrics">
                <div className="stats-grid">
                    <StatsCard
                        title="Total Projects"
                        value={stats.totalProjects}
                        change={stats.change}
                        trend={stats.totalProjects > 0 ? "up" : "flat"}
                    />
                    <StatsCard
                        title="Team Members"
                        value={stats.teamMembers}
                        change={stats.teamMembers > 0 ? "+2 recently" : ""}
                        trend={stats.teamMembers > 0 ? "up" : "flat"}
                    />
                    <StatsCard
                        title="Data Processed"
                        value={`${stats.dataProcessed}`}
                        change={stats.dataProcessed > 0 ? `+${Math.floor(stats.dataProcessed / 10)} this month` : ""}
                        trend={stats.dataProcessed > 0 ? "up" : "flat"}
                    />
                    <ProcessingTime processingTime={stats.processingTime} />
                </div>
            </section>

            {/* Быстрые действия */}
            <section className="quick-actions-section">
                <QuickActions />
            </section>

            {/* Основной контент */}
            <section className="dashboard-content">
                <div className="content-main">
                    <ActivityOverview />
                    <div className="charts-grid">
                        <MetricsChart />
                    </div>
                </div>

                <div className="content-sidebar">
                    <RecentActivity />
                    <TeamMembers />
                </div>
            </section>
        </div>
    );
};

export default Dashboard;