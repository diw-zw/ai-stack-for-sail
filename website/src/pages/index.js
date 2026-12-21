import React from 'react';
import Layout from '@theme/Layout';
import Link from '@docusaurus/Link';

import styles from './index.module.css';

const sections = [
  {
    title: 'Infrastructure',
    description:
      'Explore the SAIL Infra Stack, core platform components, training and inference runtimes, and shared platform projects.',
    to: '/docs/infra',
    linkLabel: 'Explore infrastructure',
  },
  {
    title: 'Blueprints',
    description:
      'Find scenario-oriented entry points for training recipes, SGLang and vLLM inference, and RBG orchestration.',
    to: '/docs/blueprints',
    linkLabel: 'Browse blueprints',
  },
  {
    title: 'Guidance',
    description:
      'Learn about benchmarking, observability, networking, startup performance, dynamic resource allocation, and troubleshooting.',
    to: '/docs/guidance',
    linkLabel: 'Read guidance',
  },
];

function SectionCard({title, description, to, linkLabel}) {
  return (
    <article className={styles.card}>
      <h2>{title}</h2>
      <p>{description}</p>
      <Link className={styles.cardLink} to={to}>
        {linkLabel} →
      </Link>
    </article>
  );
}

export default function Home() {
  return (
    <Layout description="Documentation for the AI Stack for SAIL community">
      <header className={styles.hero}>
        <div className="container">
          <p className={styles.eyebrow}>flytiger-eco community</p>
          <h1>AI Stack for SAIL</h1>
          <p className={styles.heroSubtitle}>
            One documentation hub for infrastructure, AI workload blueprints,
            and operational guidance across the SAIL ecosystem.
          </p>
          <div className={styles.heroActions}>
            <Link className={styles.primaryButton} to="/docs/infra">
              Get started
            </Link>
            <Link className={styles.secondaryButton} to="/docs/intro">
              Project overview
            </Link>
          </div>
        </div>
      </header>

      <main>
        <section className={styles.section}>
          <div className="container">
            <div className={styles.cardGrid}>
              {sections.map((section) => (
                <SectionCard key={section.title} {...section} />
              ))}
            </div>
          </div>
        </section>

        <section className={styles.ecosystem}>
          <div className="container">
            <p className={styles.eyebrow}>A stack broader than infrastructure</p>
            <h2>Documentation for the whole ecosystem</h2>
            <p>
              The site indexes 23 public flytiger-eco repositories, including
              the secondary <code>sail-infra-stack</code> tool, and tracks
              selected external projects such as SGLang RoleBasedGroup (RBG).
              Planned categories remain visible without implying that an
              implementation is already available.
            </p>
            <Link className={styles.cardLink} to="/docs/intro">
              See the ecosystem map →
            </Link>
          </div>
        </section>
      </main>
    </Layout>
  );
}
