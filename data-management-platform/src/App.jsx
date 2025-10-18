import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import './App.css';
import Sidebar from './components/Sidebar/Sidebar';
import Dashboard from './components/Dashboard/Dashboard';
import Overview from './components/Overview/Overview';
import ExcelProcessor from './components/ExcelProcessor/ExcelProcessor';
import Files from './components/Files/Files';
import DataManagement from './components/DataManagement/DataManagement';
import MaterialTests from './components/MaterialTests/MaterialTests';
import TableEditor from './components/TableEditor/TableEditor';

function App() {
    return (
        <Router>
            <div className="app">
                <Sidebar />
                <main className="main-content">
                    <Routes>
                        <Route path="/" element={<Dashboard />} />
                        <Route path="/overview" element={<Overview />} />
                        <Route path="/excel-processor" element={<ExcelProcessor />} />
                        <Route path="/files" element={<Files />} />
                        <Route path="/data-management" element={<DataManagement />} />
                        <Route path="/material-tests" element={<MaterialTests />} />
                        <Route path="/table-editor/:tableName" element={<TableEditor />} />
                    </Routes>
                </main>
            </div>
        </Router>
    );
}

export default App;