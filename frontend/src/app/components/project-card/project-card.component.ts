import { Component, inject, input, OnDestroy, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { DomSanitizer, SafeHtml } from '@angular/platform-browser';
// @ts-ignore
import AnsiToHtml from 'ansi-to-html';
import { MatCardModule } from '@angular/material/card';
import { MatListModule } from '@angular/material/list';
import { MatIconModule } from '@angular/material/icon';
import { MatButtonModule } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatDividerModule } from '@angular/material/divider';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { Project } from '../../models/project.model';
import { ProjectService, ServiceStatus } from '../../services/project.service';

@Component({
  selector: 'app-project-card',
  standalone: true,
  imports: [
    CommonModule,
    MatCardModule,
    MatListModule,
    MatIconModule,
    MatButtonModule,
    MatChipsModule,
    MatDividerModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './project-card.component.html',
  styleUrl: './project-card.component.scss',
})
export class ProjectCardComponent implements OnInit, OnDestroy {
  project = input.required<Project>();

  private projectService = inject(ProjectService);
  private sanitizer = inject(DomSanitizer);
  private ansiConverter = new AnsiToHtml({ escapeXML: true });
  private pollInterval: ReturnType<typeof setInterval> | null = null;
  private wsConnections = new Map<string, WebSocket>();

  statuses = signal<Record<string, ServiceStatus>>({});
  loading = signal<Record<string, boolean>>({});
  logsOpen = signal<Record<string, boolean>>({});
  logs = signal<Record<string, string[]>>({});

  ngOnInit() {
    this.pollStatuses();
    this.pollInterval = setInterval(() => this.pollStatuses(), 3000);
  }

  ngOnDestroy() {
    if (this.pollInterval) clearInterval(this.pollInterval);
    this.wsConnections.forEach((ws) => ws.close());
  }

  private pollStatuses() {
    for (const service of this.project().services) {
      this.projectService
        .getServiceStatus(this.project().name, service.name)
        .subscribe({ next: (res) => this.setStatus(service.name, res.status) });
    }
  }

  private setStatus(serviceName: string, status: ServiceStatus) {
    this.statuses.update((s) => ({ ...s, [serviceName]: status }));
  }

  private setLoading(serviceName: string, value: boolean) {
    this.loading.update((l) => ({ ...l, [serviceName]: value }));
  }

  getStatus(serviceName: string): ServiceStatus {
    return this.statuses()[serviceName] ?? 'stopped';
  }

  isLoading(serviceName: string): boolean {
    return this.loading()[serviceName] ?? false;
  }

  isLogsOpen(serviceName: string): boolean {
    return this.logsOpen()[serviceName] ?? false;
  }

  getLogs(serviceName: string): string[] {
    return this.logs()[serviceName] ?? [];
  }

  toHtml(line: string): SafeHtml {
    return this.sanitizer.bypassSecurityTrustHtml(this.ansiConverter.toHtml(line));
  }

  start(serviceName: string) {
    this.setLoading(serviceName, true);
    this.projectService.startService(this.project().name, serviceName).subscribe({
      next: () => {
        this.setStatus(serviceName, 'running');
        this.setLoading(serviceName, false);
        if (this.isLogsOpen(serviceName)) {
          this.connectWs(serviceName);
        }
      },
      error: () => this.setLoading(serviceName, false),
    });
  }

  stop(serviceName: string) {
    this.setLoading(serviceName, true);
    this.projectService.stopService(this.project().name, serviceName).subscribe({
      next: () => {
        this.setStatus(serviceName, 'stopped');
        this.setLoading(serviceName, false);
        this.disconnectWs(serviceName);
      },
      error: () => this.setLoading(serviceName, false),
    });
  }

  openInCursor(serviceName: string) {
    this.projectService.openInCursor(this.project().name, serviceName).subscribe();
  }

  toggleLogs(serviceName: string) {
    const open = !this.isLogsOpen(serviceName);
    this.logsOpen.update((l) => ({ ...l, [serviceName]: open }));
    if (open) {
      this.logs.update((l) => ({ ...l, [serviceName]: [] }));
      this.connectWs(serviceName);
    } else {
      this.disconnectWs(serviceName);
    }
  }

  private connectWs(serviceName: string) {
    this.disconnectWs(serviceName);
    const url = `ws://localhost:8080/api/projects/${this.project().name}/services/${serviceName}/logs/ws`;
    const ws = new WebSocket(url);
    ws.onmessage = (event) => {
      this.logs.update((l) => ({
        ...l,
        [serviceName]: [...(l[serviceName] ?? []), event.data],
      }));
    };
    ws.onerror = () => this.disconnectWs(serviceName);
    this.wsConnections.set(serviceName, ws);
  }

  private disconnectWs(serviceName: string) {
    const ws = this.wsConnections.get(serviceName);
    if (ws) {
      ws.close();
      this.wsConnections.delete(serviceName);
    }
  }
}
